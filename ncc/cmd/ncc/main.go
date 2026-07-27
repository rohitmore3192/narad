package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/algoiq/narad/ncc/internal/aiops"
	"github.com/algoiq/narad/ncc/internal/auth"
	"github.com/algoiq/narad/ncc/internal/automation"
	"github.com/algoiq/narad/ncc/internal/blueprint"
	"github.com/algoiq/narad/ncc/internal/config"
	"github.com/algoiq/narad/ncc/internal/database"
	"github.com/algoiq/narad/ncc/internal/graph"
	"github.com/algoiq/narad/ncc/internal/grpcserver"
	"github.com/algoiq/narad/ncc/internal/guardian"
	"github.com/algoiq/narad/ncc/internal/infra"
	"github.com/algoiq/narad/ncc/internal/marketplace"
	"github.com/algoiq/narad/ncc/internal/nir"
	"github.com/algoiq/narad/ncc/internal/notifier"
	"github.com/algoiq/narad/ncc/internal/observability"
	dbplugin "github.com/algoiq/narad/ncc/internal/plugins/database"
	"github.com/algoiq/narad/ncc/internal/plugins/messaging"
	"github.com/algoiq/narad/ncc/internal/plugins/proxy"
	"github.com/algoiq/narad/ncc/internal/plugins/runtime"
	"github.com/algoiq/narad/ncc/internal/plugins/tunnel"
	"github.com/algoiq/narad/ncc/internal/ral"
	"github.com/algoiq/narad/ncc/internal/scheduler"
	"github.com/algoiq/narad/ncc/internal/server"
	"github.com/algoiq/narad/ncc/internal/state"
	"github.com/algoiq/narad/ncc/internal/tenancy"
	"github.com/algoiq/narad/ncc/internal/versioning"
)

func main() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load config")
	}

	secCfg := config.LoadSecurityConfig()
	if secCfg.ProductionMode {
		server.SetProductionMode()
		log.Info().Msg("Production mode enabled — strict security headers active")
	}

	tlsCfg := config.LoadTLSConfig()

	setLogLevel(cfg.Logging.Level)

	dbConfig := database.DatabaseConfig{
		Driver:          cfg.Database.Driver,
		Host:            cfg.Database.Host,
		Port:            cfg.Database.Port,
		Name:            cfg.Database.Name,
		User:            cfg.Database.User,
		Password:        cfg.Database.Password,
		SSLMode:         cfg.Database.SSLMode,
		MaxOpenConns:    cfg.Database.MaxOpenConns,
		MaxIdleConns:    cfg.Database.MaxIdleConns,
		ConnMaxLifetime: cfg.Database.ConnMaxLifetime,
	}
	db, err := database.Connect(dbConfig)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	defer db.Close()

	if err := database.Migrate(db, cfg.Database.Driver); err != nil {
		log.Fatal().Err(err).Msg("failed to run migrations")
	}

	// ─── Infrastructure ────────────────────────────

	redisClient, err := infra.NewRedisClient(cfg.Redis.Host, cfg.Redis.Port, cfg.Redis.Password, cfg.Redis.DB)
	if err != nil {
		log.Warn().Err(err).Msg("Redis unavailable — continuing without cache")
	} else {
		defer redisClient.Close()
	}

	natsClient, err := infra.NewNATSClient(cfg.NATS.URL)
	if err != nil {
		log.Warn().Err(err).Msg("NATS unavailable — continuing without message bus")
	} else {
		defer natsClient.Close()
		// Subscribe to config changes
		natsClient.Subscribe("config.changed", func(data []byte) {
			log.Info().Str("data", string(data)).Msg("config change received")
		})
	}

	infra.InitMetrics()
	infra.StartMetricsUpdater(db, 15*time.Second)

	notif := notifier.NewNotifier()
	_ = notif // Reserved for alert engine integration (Sprint 2)

	var cacheSvc *server.CacheService
	var eventPub *server.EventPublisher

	if redisClient != nil {
		cacheSvc = server.NewCacheService(redisClient.Client)
		log.Info().Msg("Redis cache service initialized")
	}

	if natsClient != nil {
		eventPub = server.NewEventPublisher(natsClient.Conn)
		log.Info().Msg("NATS event publisher initialized")
	}
	_ = cacheSvc
	_ = eventPub

	// ─── NIR: Infrastructure Registry (V4 Foundation) ────

	registry := nir.New(db)
	nirHandler := nir.NewHandler(registry)
	log.Info().Msg("Narad Infrastructure Registry (NIR) initialized")

	// ─── RAL: Runtime Abstraction Layer (V4.5 Foundation) ────

	ralLayer := ral.New(db)

	// Register runtime plugins
	ralLayer.RegisterPlugin(runtime.NewNodeRuntimePlugin())
	ralLayer.RegisterPlugin(runtime.NewDotNetRuntimePlugin())
	ralLayer.RegisterPlugin(runtime.NewContainerRuntimePlugin())
	ralLayer.RegisterPlugin(runtime.NewPythonRuntimePlugin())
	ralLayer.RegisterPlugin(runtime.NewJavaRuntimePlugin())
	ralLayer.RegisterPlugin(runtime.NewGoRuntimePlugin())
	ralLayer.RegisterPlugin(runtime.NewPHPRuntimePlugin())
	ralLayer.RegisterPlugin(runtime.NewWindowsServicePlugin())

	ralLayer.RegisterPlugin(dbplugin.NewPostgreSQLPlugin())
	ralLayer.RegisterPlugin(dbplugin.NewRedisPlugin())
	ralLayer.RegisterPlugin(dbplugin.NewMySQLPlugin())
	ralLayer.RegisterPlugin(dbplugin.NewSQLServerPlugin())
	ralLayer.RegisterPlugin(dbplugin.NewMongoDBPlugin())

	ralLayer.RegisterPlugin(messaging.NewRabbitMQPlugin())
	ralLayer.RegisterPlugin(messaging.NewKafkaPlugin())

	ralLayer.RegisterPlugin(tunnel.NewWireGuardPlugin())
	ralLayer.RegisterPlugin(tunnel.NewCloudflarePlugin())
	ralLayer.RegisterPlugin(tunnel.NewFRPPlugin())
	ralLayer.RegisterPlugin(tunnel.NewSSHPlugin())

	log.Info().Int("plugins", ralLayer.Registry().Count()).Msg("RAL initialized with runtime plugins")

	// ─── Scheduler ─────────────────────────────────

	sched := scheduler.New(db, &scheduler.DefaultExecutor{})
	schedHandler := scheduler.NewHandler(sched)
	sched.Start()
	defer sched.Stop()
	log.Info().Msg("Scheduler started")

	// ─── Desired State Engine ──────────────────────

	submitRepairJob := func(jobType, entityType, entityID, serverID string, payload interface{}) (string, error) {
		job, err := sched.Submit(context.Background(), scheduler.JobType(jobType), entityType, entityID, serverID, payload, "desired_state_engine")
		if err != nil {
			return "", err
		}
		return job.ID, nil
	}

	dse := state.New(db, submitRepairJob)
	dse.Start(10 * time.Second)
	defer dse.Stop()
	log.Info().Msg("Desired State Engine started (10s reconcile interval)")

	// ─── Traffic Controller ───────────────────────

	trafficCtrl := traffic.New(db)

	// ─── Marketplace ──────────────────────────────

	mktSubmitJob := func(jobType, entityType, entityID, serverID string, payload interface{}) (string, error) {
		job, err := sched.Submit(context.Background(), scheduler.JobType(jobType), entityType, entityID, serverID, payload, "marketplace")
		if err != nil {
			return "", err
		}
		return job.ID, nil
	}
	mkt := marketplace.New(db, mktSubmitJob)

	// ─── Blueprint Engine ─────────────────────────

	bpSubmitJob := func(jobType, entityType, entityID, serverID string, payload interface{}) (string, error) {
		job, err := sched.Submit(context.Background(), scheduler.JobType(jobType), entityType, entityID, serverID, payload, "blueprint")
		if err != nil {
			return "", err
		}
		return job.ID, nil
	}
	bpEngine := blueprint.NewWorkflowEngine(db, bpSubmitJob)
	bpHandler := blueprint.NewHandler(bpEngine)
	log.Info().Msg("Blueprint Engine initialized with builtin templates")

	// ─── Guardian Security Engine ─────────────────

	naradGuardian := guardian.New(db)
	guardianHandler := guardian.NewHandler(naradGuardian)
	log.Info().Msg("Narad Guardian initialized — code integrity & supply chain security")

	// ─── Knowledge Graph (Phase 6) ─────────────────

	knowledgeGraph := graph.New(db)
	graphHandler := graph.NewHandler(knowledgeGraph)
	log.Info().Msg("Knowledge Graph initialized")

	// ─── Automation Engine (Phase 7) ───────────────

	autoSubmitJob := func(jobType, entityType, entityID, serverID string, payload interface{}) (string, error) {
		job, err := sched.Submit(context.Background(), scheduler.JobType(jobType), entityType, entityID, serverID, payload, "automation")
		if err != nil {
			return "", err
		}
		return job.ID, nil
	}
	autoEngine := automation.New(db, autoSubmitJob)
	autoHandler := automation.NewHandler(autoEngine)
	autoEngine.Start(15 * time.Second)
	defer autoEngine.Stop()
	log.Info().Msg("Automation Engine initialized with builtin rules")

	// ─── Tenancy (Phase 8) ─────────────────────────

	tenancyMgr := tenancy.New(db)
	log.Info().Msg("Multi-tenancy manager initialized")

	// ─── Version Control (Phase 9) ─────────────────

	versionEngine := versioning.New(db)
	log.Info().Msg("Infrastructure version control initialized")

	// ─── Enterprise Observability (Phase 10) ───────

	obsEngine := observability.New(db)
	log.Info().Msg("Enterprise observability engine initialized")

	// ─── WireGuard Tunnel Orchestrator ─────────────

	wgOrchestrator := server.NewWGTunnelOrchestrator(db, cfg.Server.Host+":51820")
	log.Info().Str("ncc_pubkey", wgOrchestrator.NCCPublicKey()[:16]+"...").Msg("WireGuard tunnel orchestrator initialized — NCC is the hub")

	agentDL := server.NewAgentDownloadHandler()
	log.Info().Msg("Agent download endpoint ready")

	seedSvc := server.NewSeedService(db)

	// ─── gRPC Agent Server ────────────────────────

	agentGRPC, err := grpcserver.NewAgentServer(db, 8443)
	if err != nil {
		log.Warn().Err(err).Msg("gRPC server unavailable — continuing without agent gRPC")
	} else {
		defer agentGRPC.GracefulStop()
	}

	// ─── Initialize services ────────────────────────

	tokenService := auth.NewTokenService(
		cfg.Auth.JWTSecret,
		cfg.Auth.AccessTokenTTL,
		cfg.Auth.RefreshTokenTTL,
		cfg.Server.Host,
	)

	authRepo := auth.NewRepository(db)
	authService := auth.NewService(authRepo, tokenService)

	authHandler := server.NewAuthHandler(authService)
	userHandler := server.NewUserHandler(authRepo)
	serverRepo := server.NewServerRepository(db)
	serverHandler := server.NewServerHandler(serverRepo)
	orgRepo := server.NewOrgRepository(db)
	orgHandler := server.NewOrgHandler(orgRepo)
	swRepo := server.NewSoftwareRepository(db)
	swHandler := server.NewSoftwareHandler(swRepo)
	svcRepo := server.NewServiceRepository(db)
	svcHandler := server.NewServiceHandler(svcRepo)
	connRepo := server.NewConnectionRepository(db)
	connHandler := server.NewConnectionHandler(connRepo)
	tunRepo := server.NewTunnelRepository(db)
	tunHandler := server.NewTunnelHandler(tunRepo)
	healthEngine := server.NewHealthEngine(db)
	discovery := server.NewDiscoveryEngine(db)
	routing := server.NewRoutingEngine(db)
	sdkMgr := server.NewSDKManager(db)
	connectorRepo := server.NewConnectorRepository(db)
	connectorHandler := server.NewConnectorHandler(connectorRepo)
	apiRepo := server.NewAPIRepository(db)
	apiHandler := server.NewAPIHandler(apiRepo)
	monitor := server.NewMonitorEngine(db)
	logEngine := server.NewLogEngine(db)
	alertEngine := server.NewAlertEngine(db)
	rcaEngine := server.NewRCAEngine(db)
	aiAssistant := server.NewAIAssistant(db)
	security := server.NewSecurityPlatform(db)
	haMgr := server.NewHAManager(db)
	release := server.NewReleaseManager(db)
	opsEngine := server.NewOpsEngine(db)
	backupHandler := server.NewBackupHandler(db)
	pm2Handler := server.NewPm2Handler(db)
	opsEngine.Start()
	defer opsEngine.Stop()

	// ─── AI Operations Platform ──────────────────────

	llmRouter := aiops.NewLLMRouter(aiops.ProviderDeepSeek)

	// Register LLM providers (configure via env vars in production)
	if key := os.Getenv("NARAD_DEEPSEEK_KEY"); key != "" {
		llmRouter.Register(aiops.NewDeepSeekClient("https://api.deepseek.com/v1", key))
	}
	if key := os.Getenv("NARAD_OPENAI_KEY"); key != "" {
		llmRouter.Register(aiops.NewOpenAIClient("https://api.openai.com/v1", key))
	}
	if key := os.Getenv("NARAD_CLAUDE_KEY"); key != "" {
		llmRouter.Register(aiops.NewClaudeClient("https://api.anthropic.com/v1", key))
	}

	governor := aiops.NewGovernor(db)
	orchestrator := aiops.NewOrchestrator(db, llmRouter, governor)

	// Register specialized AI agents
	orchestrator.Register(aiops.NewNaradSentinel(db, llmRouter))
	orchestrator.Register(aiops.NewTunnelMaster(db, llmRouter))
	orchestrator.Register(aiops.NewLatencyOptimizer(db, llmRouter))
	orchestrator.Register(aiops.NewServiceGuardian(db, llmRouter))
	orchestrator.Register(aiops.NewDependencyAnalyzer(db, llmRouter))
	orchestrator.Register(aiops.NewLogIntelligence(db, llmRouter))
	orchestrator.Register(aiops.NewRCAInvestigator(db, llmRouter))
	orchestrator.Register(aiops.NewSelfHealingAgent(db, llmRouter))
	orchestrator.Register(aiops.NewCapacityPlanner(db, llmRouter))
	orchestrator.Register(aiops.NewSecuritySentinel(db, llmRouter))
	orchestrator.Register(aiops.NewKnowledgeManager(db, llmRouter))
	orchestrator.Register(aiops.NewOperationsAnalyst(db, llmRouter))
	orchestrator.Register(aiops.NewConnectorManagerAgent(db, llmRouter))

	orchestrator.Start()
	defer orchestrator.Stop()

	twin := aiops.NewDigitalTwin(db)
	kg := aiops.NewKnowledgeGraph(db)
	scorer := aiops.NewAIPerformanceScorer(db)
	aiHandler := aiops.NewAIHandler(orchestrator, governor, twin, kg, scorer)

	// ─── AI Gateway V5 (Phase 5 — Enterprise AI Platform) ──

	aiGateway := aiops.NewAIGateway(db, llmRouter, orchestrator)
	aiHandlerV5 := aiops.NewAIHandlerV5(aiGateway)
	log.Info().Int("agents", len(aiGateway.GetAgents())).Msg("AI Gateway V5 initialized with agent framework")

	wsHub := server.NewWSHub()

	authMiddleware := auth.Middleware(tokenService)
	adminOnly := auth.RequireRole(auth.RoleSuperAdmin, auth.RoleAdmin)

	// ─── Router ─────────────────────────────────────

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))
	r.Use(server.TracingMiddleware) // OpenTelemetry-compatible tracing
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.Server.CORS.AllowedOrigins,
		AllowedMethods:   cfg.Server.CORS.AllowedMethods,
		AllowedHeaders:   cfg.Server.CORS.AllowedHeaders,
		AllowCredentials: true,
		MaxAge:           cfg.Server.CORS.MaxAge,
	}))

	// Tiered rate limiting: auth 30/min, AI 30/min, CRUD 300/min, health 600/min
	tieredLimiter := server.TieredRateLimiter(server.DefaultRateLimitTiers)

	r.Use(tieredLimiter)
	r.Use(server.SecurityHeaders)
	r.Use(server.CompressionMiddleware)
	r.Use(server.CacheControlMiddleware)
	r.Use(server.BodyLimit(10 << 20))
	r.Use(server.CSRFMiddleware)
	r.Use(server.SanitizeMiddleware)

	// Redis response caching (5-min TTL for GET endpoints)
	if cacheSvc != nil {
		cachedPaths := []string{"/api/v1/servers", "/api/v1/apis", "/api/v1/services", "/api/v1/connections", "/api/v1/software", "/api/v1/monitoring/dashboard"}
		r.Use(server.ResponseCacheMiddleware(cacheSvc, 5*time.Minute, cachedPaths...))
		log.Info().Msg("Redis response cache enabled for 6 paths (5-min TTL)")
	}

	// Prometheus metrics middleware
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(ww, r)
			infra.HttpRequestsTotal.With(prometheus.Labels{
				"method": r.Method, "path": r.URL.Path,
				"status": fmt.Sprintf("%d", ww.Status()),
			}).Inc()
			infra.HttpRequestDuration.With(prometheus.Labels{
				"method": r.Method, "path": r.URL.Path,
			}).Observe(time.Since(start).Seconds())
		})
	})

	r.Get("/metrics", infra.MetricsHandler().ServeHTTP)
	r.Get("/ws", wsHub.HandleWebSocket)
	r.Get("/api/docs", server.OpenAPISpec)

	// Serve dashboard as SPA (fallback to index.html for client-side routing)
	dashboardDir := os.Getenv("NARAD_DASHBOARD_DIR")
	if dashboardDir == "" {
		dashboardDir = "dashboard/dist"
	}
	if _, err := os.Stat(dashboardDir); err == nil {
		fs := http.FileServer(http.Dir(dashboardDir))
		r.Handle("/*", http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			path := filepath.Join(dashboardDir, req.URL.Path)
			if _, err := os.Stat(path); os.IsNotExist(err) {
				http.ServeFile(w, req, filepath.Join(dashboardDir, "index.html"))
				return
			}
			fs.ServeHTTP(w, req)
		}))
		log.Info().Str("dir", dashboardDir).Msg("Serving dashboard with SPA fallback")
	} else {
		log.Warn().Str("dir", dashboardDir).Msg("Dashboard directory not found")
	}

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", serverHandler.Health)
		r.Get("/monitoring/health", healthEngine.SystemHealth)
		r.Get("/monitoring/dashboard", healthEngine.DashboardSummary)

		// Auth — public
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", authHandler.Register)
			r.Post("/login", authHandler.Login)
			r.Post("/refresh", authHandler.RefreshToken)
		})

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Post("/auth/logout", authHandler.Logout)
			r.Get("/auth/me", authHandler.Me)
			r.Post("/auth/mfa/setup", authHandler.SetupMFA)
			r.Post("/auth/mfa/enable", authHandler.EnableMFA)
			r.Post("/auth/change-password", userHandler.ChangePassword)
		})

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Use(adminOnly)
			r.Get("/users", userHandler.List)
			r.Get("/users/{id}", userHandler.Get)
			r.Put("/users/{id}/role", userHandler.UpdateRole)
			r.Post("/users/{id}/deactivate", userHandler.Deactivate)
			r.Post("/users/{id}/activate", userHandler.Activate)
		})

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Get("/servers", serverHandler.List)
			r.Post("/servers", serverHandler.Create)
			r.Get("/servers/{id}", serverHandler.Get)
			r.Put("/servers/{id}", serverHandler.Update)
			r.Patch("/servers/{id}", serverHandler.Update)
			r.Delete("/servers/{id}", serverHandler.Delete)
			r.Get("/servers/{id}/health", serverHandler.Health)
		})

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Post("/agents/register", serverHandler.RegisterAgent)
			r.Post("/agents/heartbeat", serverHandler.AgentHeartbeat)
		})

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Get("/organizations", orgHandler.ListOrgs)
			r.Post("/organizations", orgHandler.CreateOrg)
			r.Get("/organizations/{orgID}/environments", orgHandler.ListEnvs)
			r.Post("/organizations/{orgID}/environments", orgHandler.CreateEnv)
		})

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Get("/environments/{envID}/sites", orgHandler.ListSites)
			r.Post("/environments/{envID}/sites", orgHandler.CreateSite)
			r.Post("/sites/{siteID}/servers", orgHandler.AssignServer)
			r.Delete("/sites/{siteID}/servers/{serverID}", orgHandler.RemoveServer)
		})

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Get("/software", swHandler.List)
			r.Post("/servers/{serverID}/software", swHandler.Create)
			r.Get("/software/{id}", swHandler.Get)
			r.Patch("/software/{id}", swHandler.Update)
			r.Delete("/software/{id}", swHandler.Delete)
			r.Get("/software/{id}/versions", swHandler.ListVersions)
			r.Post("/software/{id}/versions", swHandler.AddVersion)
			r.Post("/software/{id}/dependencies", swHandler.AddDependency)
			r.Get("/software/{id}/dependencies", swHandler.ListDependencies)
			r.Post("/software/{id}/health-check", swHandler.ConfigureHealthCheck)
		})

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Get("/services", svcHandler.List)
			r.Post("/services", svcHandler.Create)
			r.Get("/services/{id}", svcHandler.Get)
			r.Get("/services/{id}/instances", svcHandler.ListInstances)
			r.Post("/services/{id}/instances", svcHandler.RegisterInstance)
			r.Patch("/services/{id}/instances/{instanceID}", svcHandler.UpdateInstance)
			r.Post("/services/{id}/capabilities", svcHandler.AddCapability)
			r.Get("/services/{id}/capabilities", svcHandler.ListCapabilities)
			r.Get("/services/capabilities/search", svcHandler.SearchCapabilities)
		})

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Get("/connections", connHandler.List)
			r.Post("/connections", connHandler.Create)
			r.Get("/connections/{id}", connHandler.Get)
			r.Delete("/connections/{id}", connHandler.Delete)
			r.Post("/connections/{id}/test", connHandler.Test)
			r.Post("/connections/{id}/enable", connHandler.Enable)
			r.Post("/connections/{id}/disable", connHandler.Disable)
			r.Post("/connections/{id}/template", connHandler.SaveTemplate)
			r.Get("/connections/templates", connHandler.ListTemplates)
			r.Post("/connections/from-template", connHandler.CreateFromTemplate)
		})

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Post("/tunnels", tunHandler.Create)
			r.Get("/tunnels/{id}", tunHandler.Get)
			r.Patch("/tunnels/{id}/status", tunHandler.Status)
			r.Post("/tunnels/{id}/metrics", tunHandler.Metrics)
			r.Post("/tunnels/{id}/reconnect", tunHandler.Reconnect)
			r.Post("/tunnels/{id}/close", tunHandler.Close)
		})

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Get("/discovery/services", discovery.ListAll)
			r.Get("/discovery/resolve/{name}", discovery.Resolve)
			r.Get("/discovery/capabilities", discovery.DiscoverByCapability)
		})

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Get("/routing/strategies", routing.ListStrategies)
			r.Get("/routing/route/{name}", routing.ComputeRoute)
			r.Get("/routing/policy/{name}", routing.GetPolicy)
			r.Put("/routing/policy/{name}", routing.SetPolicy)
		})

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Post("/sdk/register", sdkMgr.Register)
			r.Get("/sdk/clients", sdkMgr.List)
			r.Get("/sdk/clients/{id}", sdkMgr.Get)
			r.Post("/sdk/clients/{id}/rotate-key", sdkMgr.RegenerateKey)
			r.Post("/sdk/clients/{id}/deactivate", sdkMgr.Deactivate)
			r.Get("/sdk/versions", sdkMgr.Versions)
		})

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Get("/connectors/catalog", connectorHandler.Catalog)
			r.Get("/connectors", connectorHandler.List)
			r.Post("/connectors", connectorHandler.Create)
			r.Get("/connectors/{id}", connectorHandler.Get)
			r.Patch("/connectors/{id}/status", connectorHandler.Status)
			r.Post("/connectors/{id}/test", connectorHandler.Test)
			r.Delete("/connectors/{id}", connectorHandler.Delete)
		})

		// API Registry
		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Get("/apis", apiHandler.List)
			r.Post("/apis", apiHandler.Create)
			r.Post("/apis/import", apiHandler.ImportOpenAPI)
			r.Get("/apis/{id}", apiHandler.Get)
			r.Put("/apis/{id}", apiHandler.Update)
			r.Delete("/apis/{id}", apiHandler.Delete)
			r.Get("/apis/{id}/export", apiHandler.ExportOpenAPI)
			r.Get("/apis/{id}/versions", apiHandler.ListVersions)
			r.Post("/apis/{id}/versions", apiHandler.AddVersion)
		})

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Get("/monitoring/metrics", monitor.SystemMetrics)
			r.Post("/monitoring/metrics", monitor.RecordMetrics)
			r.Get("/monitoring/metrics/{id}", monitor.ServerMetrics)
		})

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Post("/logs/ingest", logEngine.Ingest)
			r.Get("/logs/search", logEngine.Search)
			r.Get("/audit", logEngine.AuditTrail)
		})

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Get("/alerts/rules", alertEngine.ListRules)
			r.Post("/alerts/rules", alertEngine.CreateRule)
			r.Delete("/alerts/rules/{id}", alertEngine.DeleteRule)
			r.Get("/alerts", alertEngine.ListAlerts)
			r.Post("/alerts/{id}/acknowledge", alertEngine.Acknowledge)
			r.Post("/alerts/{id}/resolve", alertEngine.Resolve)
			r.Get("/alerts/channels", alertEngine.Channels)
		})

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Get("/incidents", rcaEngine.ListIncidents)
			r.Post("/incidents", rcaEngine.CreateIncident)
			r.Get("/incidents/{id}", rcaEngine.GetIncident)
			r.Get("/incidents/{id}/timeline", rcaEngine.Timeline)
			r.Post("/incidents/{id}/timeline", rcaEngine.AddTimelineEvent)
			r.Post("/incidents/{id}/rca", rcaEngine.CreateReport)
			r.Get("/incidents/{id}/rca", rcaEngine.GetReport)
		})

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Post("/ai/analyze", aiAssistant.Analyze)
			r.Get("/ai/health", aiAssistant.HealthAnalysis)
			r.Get("/ai/search", aiAssistant.KnowledgeSearch)
		})

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Get("/security/certificates", security.ListCertificates)
			r.Post("/security/certificates", security.RegisterCertificate)
			r.Post("/security/certificates/{id}/revoke", security.RevokeCertificate)
			r.Get("/security/audit-policies", security.AuditPolicies)
		})

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Get("/ha/cluster", haMgr.ClusterStatus)
			r.Get("/ha/backup-tunnels", haMgr.BackupTunnels)
			r.Post("/ha/backup-tunnels", haMgr.CreateBackupTunnel)
			r.Post("/ha/backup-tunnels/{id}/failover", haMgr.Failover)
			r.Get("/ha/dr-config", haMgr.DRConfig)
		})

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Get("/system/info", release.SystemInfo)
			r.Get("/system/benchmark", release.Benchmark)
			r.Get("/system/release-notes", release.ReleaseNotes)
			r.Post("/system/seed", seedSvc.LoadSeedData)
			r.Get("/system/seed/status", seedSvc.SeedStatus)
			r.Get("/system/diagnostics", backupHandler.ListBackups)
			r.Post("/system/backup", backupHandler.CreateBackup)
			r.Get("/system/backups", backupHandler.ListBackups)
			r.Get("/system/backups/{id}", backupHandler.RestoreBackup)
			r.Get("/system/backups/{id}/export", backupHandler.ExportBackup)
		})

		// AI Operations Platform — protected
		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Get("/ai/summary", aiHandler.ExecutiveSummary)
			r.Get("/ai/agents", aiHandler.ListAgents)
			r.Post("/ai/events", aiHandler.EmitEvent)
			r.Get("/ai/maturity", aiHandler.MaturityLevel)
			r.Get("/ai/governance/mode", aiHandler.GetMode)
			r.Put("/ai/governance/mode", aiHandler.SetMode)
			r.Get("/ai/governance/approvals", aiHandler.ListApprovals)
			r.Post("/ai/governance/approvals/{id}/approve", aiHandler.Approve)
			r.Post("/ai/governance/approvals/{id}/deny", aiHandler.Deny)
			r.Get("/ai/twin/snapshot", aiHandler.TwinSnapshot)
			r.Post("/ai/twin/simulate", aiHandler.TwinSimulate)
			r.Get("/ai/graph", aiHandler.GraphQuery)
			r.Get("/ai/scores/global", aiHandler.GlobalScore)
			r.Get("/ai/scores/server/{id}", aiHandler.ScoreServer)
			r.Post("/ai/self-heal", aiHandler.SelfHeal)
			r.Post("/ai/investigate/{id}", aiHandler.Investigate)
		})

		// Operations — protected
		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Get("/operations/bod", opsEngine.BODChecklist)
			r.Get("/operations/eod", opsEngine.EODSummary)
			r.Get("/operations/tasks", opsEngine.ListTasks)
			r.Patch("/operations/tasks/{id}", opsEngine.ToggleTask)
			r.Post("/operations/tasks/{id}/run", opsEngine.RunTaskNow)
			r.Get("/operations/escalations", opsEngine.Escalations)
			r.Post("/operations/escalations/{id}/ack", opsEngine.AcknowledgeEscalation)
			r.Get("/operations/forecasts", opsEngine.Forecasts)
			r.Get("/operations/readiness", opsEngine.ReadinessScore)
		})
	})

	// NIR: Infrastructure Registry routes (v2 API)
	nirHandler.RegisterRoutes(r)

	// RAL: Plugin & detection routes (v2 API)
	r.Route("/api/v2/ral", func(r chi.Router) {
		r.Get("/plugins", func(w http.ResponseWriter, _ *http.Request) {
			plugins := ralLayer.Registry().List()
			type pluginInfo struct {
				Name     string   `json:"name"`
				Version  string   `json:"version"`
				Category string   `json:"category"`
				Caps     []string `json:"capabilities"`
			}
			var result []pluginInfo
			for _, p := range plugins {
				caps := make([]string, len(p.Capabilities()))
				for i, c := range p.Capabilities() {
					caps[i] = string(c)
				}
				result = append(result, pluginInfo{
					Name: p.Name(), Version: p.Version(), Category: string(p.Category()), Caps: caps,
				})
			}
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"data":%s}`, mustJSON(result))
		})
		r.Post("/detect", func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Path string `json:"path"`
			}
			json.NewDecoder(r.Body).Decode(&req)
			if req.Path == "" {
				http.Error(w, `{"error":"path is required"}`, 400)
				return
			}
			info, err := ralLayer.Detector().QuickDetect(req.Path)
			if err != nil {
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintf(w, `{"error":%q}`, err.Error())
				return
			}
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"data":%s}`, mustJSON(info))
		})
	})

	// Scheduler routes (v2 API)
	schedHandler.RegisterRoutes(r)

	// Traffic Controller routes (v2 API)
	trafficCtrl.RegisterRoutes(r)

	// Marketplace routes (v2 API)
	r.Route("/api/v2/marketplace", mkt.Routes())

	// Blueprint routes (v2 API)
	bpHandler.RegisterRoutes(r)

	// Guardian routes (v2 API)
	guardianHandler.RegisterRoutes(r)

	// Knowledge Graph routes (v2 API)
	graphHandler.RegisterRoutes(r)

	// Automation routes (v2 API)
	autoHandler.RegisterRoutes(r)

	// Tenancy routes (v2 API)
	r.Route("/api/v2/cloud", tenancyMgr.Routes())

	// Version Control routes (v2 API)
	r.Route("/api/v2/versions", versionEngine.Routes())

	// Observability routes (v2 API)
	r.Route("/api/v2/observability", obsEngine.Routes())

	// WireGuard Tunnel routes (v2 API)
	wgOrchestrator.RegisterRoutes(r)

	// Agent download routes (public)
	agentDL.RegisterRoutes(r)

	// AI V5 routes (v2 API) — Enterprise AI Platform
	aiHandlerV5.RegisterRoutes(r)

	// PM2 Manager routes (v2 API)
	pm2Handler.RegisterRoutes(r)

	httpServer := &http.Server{
		Addr:           fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:        r,
		ReadTimeout:    cfg.Server.ReadTimeout,
		WriteTimeout:   cfg.Server.WriteTimeout,
		IdleTimeout:    cfg.Server.IdleTimeout,
		MaxHeaderBytes: 1 << 20,
	}
	server.ConfigureKeepAlive(httpServer)

	go func() {
		log.Info().Int("port", cfg.Server.Port).Msg("Narad NCC starting")
		log.Info().Msg("Prometheus metrics at /metrics")
		log.Info().Msg("gRPC agent server on port 8443")

		if tlsCfg.IsEnabled() {
			log.Info().Msgf("TLS enabled — serving HTTPS on port %d", cfg.Server.Port)
			if err := httpServer.ListenAndServeTLS(tlsCfg.CertFile, tlsCfg.KeyFile); err != nil && err != http.ErrServerClosed {
				log.Fatal().Err(err).Msg("server failed")
			}
		} else {
			log.Warn().Msg("TLS disabled — serving HTTP (insecure, enable NARAD_TLS_ENABLED=true in production)")
			if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatal().Err(err).Msg("server failed")
			}
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	httpServer.Shutdown(ctx)
	log.Info().Msg("NCC stopped")
}

func setLogLevel(level string) {
	switch level {
	case "debug": zerolog.SetGlobalLevel(zerolog.DebugLevel)
	case "warn": zerolog.SetGlobalLevel(zerolog.WarnLevel)
	case "error": zerolog.SetGlobalLevel(zerolog.ErrorLevel)
	default: zerolog.SetGlobalLevel(zerolog.InfoLevel)
	}
}

func mustJSON(v interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}
