package scheduler

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type Priority int

const (
	PriorityCritical Priority = 1
	PriorityHigh     Priority = 2
	PriorityMedium   Priority = 3
	PriorityLow      Priority = 4
	PriorityBatch    Priority = 5
)

type JobStatus string

const (
	StatusQueued     JobStatus = "queued"
	StatusValidating JobStatus = "validating"
	StatusApproved   JobStatus = "approved"
	StatusDispatching JobStatus = "dispatching"
	StatusRunning    JobStatus = "running"
	StatusCompleted  JobStatus = "completed"
	StatusFailed     JobStatus = "failed"
	StatusCancelled  JobStatus = "cancelled"
	StatusRetrying   JobStatus = "retrying"
	StatusRolledBack JobStatus = "rolled_back"
)

type JobType string

const (
	JobDeploy       JobType = "deploy"
	JobRollback     JobType = "rollback"
	JobRestart      JobType = "restart"
	JobStop         JobType = "stop"
	JobStart        JobType = "start"
	JobScale        JobType = "scale"
	JobTunnelCreate JobType = "tunnel_create"
	JobTunnelRepair JobType = "tunnel_repair"
	JobCertRenew    JobType = "cert_renew"
	JobBackup       JobType = "backup"
	JobRestore      JobType = "restore"
	JobScan         JobType = "scan"
	JobMaintenance  JobType = "maintenance"
	JobHeal         JobType = "heal"
)

type Job struct {
	ID              string          `json:"id" db:"id"`
	Type            JobType         `json:"type" db:"job_type"`
	Priority        Priority        `json:"priority" db:"priority"`
	Status          JobStatus       `json:"status" db:"status"`
	EntityType      string          `json:"entity_type" db:"entity_type"`
	EntityID        string          `json:"entity_id" db:"entity_id"`
	TargetServerID  string          `json:"target_server_id" db:"target_server_id"`
	Payload         json.RawMessage `json:"payload" db:"payload"`
	Result          json.RawMessage `json:"result,omitempty" db:"result"`
	ErrorMessage    string          `json:"error_message,omitempty" db:"error_message"`
	RetryCount      int             `json:"retry_count" db:"retry_count"`
	MaxRetries      int             `json:"max_retries" db:"max_retries"`
	TimeoutSeconds  int             `json:"timeout_seconds" db:"timeout_seconds"`
	TriggeredBy     string          `json:"triggered_by" db:"triggered_by"`
	ScheduledFor    *time.Time      `json:"scheduled_for,omitempty" db:"scheduled_for"`
	StartedAt       *time.Time      `json:"started_at,omitempty" db:"started_at"`
	CompletedAt     *time.Time      `json:"completed_at,omitempty" db:"completed_at"`
	CreatedAt       time.Time       `json:"created_at" db:"created_at"`
}

type Scheduler struct {
	db       *sqlx.DB
	mu       sync.Mutex
	queue    []*Job
	executor JobExecutor
	paused   bool
	stopCh   chan struct{}

	maxConcurrentPerServer int
	maxConcurrentFleet     int
	activeJobs             map[string]int // serverID → count
	totalActive            int
}

type JobExecutor interface {
	Execute(ctx context.Context, job *Job) error
}

func New(db *sqlx.DB, executor JobExecutor) *Scheduler {
	db.Exec(`CREATE TABLE IF NOT EXISTS scheduler_jobs (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		job_type VARCHAR(50) NOT NULL,
		priority INT NOT NULL DEFAULT 3,
		status VARCHAR(20) NOT NULL DEFAULT 'queued',
		entity_type VARCHAR(50),
		entity_id VARCHAR(255),
		target_server_id VARCHAR(255),
		payload JSONB DEFAULT '{}',
		result JSONB,
		error_message TEXT,
		retry_count INT DEFAULT 0,
		max_retries INT DEFAULT 3,
		timeout_seconds INT DEFAULT 300,
		triggered_by VARCHAR(100) DEFAULT 'system',
		scheduled_for TIMESTAMPTZ,
		started_at TIMESTAMPTZ,
		completed_at TIMESTAMPTZ,
		created_at TIMESTAMPTZ DEFAULT NOW()
	)`)

	return &Scheduler{
		db:                     db,
		queue:                  make([]*Job, 0),
		executor:               executor,
		stopCh:                 make(chan struct{}),
		maxConcurrentPerServer: 3,
		maxConcurrentFleet:     50,
		activeJobs:             make(map[string]int),
	}
}

func (s *Scheduler) Submit(ctx context.Context, jobType JobType, entityType, entityID, serverID string, payload interface{}, triggeredBy string) (*Job, error) {
	p, _ := json.Marshal(payload)
	if p == nil {
		p = json.RawMessage("{}")
	}

	job := &Job{
		Type:           jobType,
		Priority:       PriorityMedium,
		Status:         StatusQueued,
		EntityType:     entityType,
		EntityID:       entityID,
		TargetServerID: serverID,
		Payload:        p,
		MaxRetries:     3,
		TimeoutSeconds: 300,
		TriggeredBy:    triggeredBy,
	}

	err := s.db.Get(job, `
		INSERT INTO scheduler_jobs (job_type, priority, status, entity_type, entity_id, target_server_id, payload, max_retries, timeout_seconds, triggered_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING *
	`, job.Type, job.Priority, job.Status, job.EntityType, job.EntityID, job.TargetServerID, job.Payload, job.MaxRetries, job.TimeoutSeconds, job.TriggeredBy)
	if err != nil {
		return nil, fmt.Errorf("submit job: %w", err)
	}

	s.mu.Lock()
	s.queue = append(s.queue, job)
	s.mu.Unlock()

	log.Info().Str("job_id", job.ID).Str("type", string(job.Type)).Str("entity", entityID).Msg("job submitted")
	return job, nil
}

func (s *Scheduler) Start() {
	go s.processLoop()
	log.Info().Msg("scheduler started")
}

func (s *Scheduler) Stop() {
	close(s.stopCh)
	log.Info().Msg("scheduler stopped")
}

func (s *Scheduler) processLoop() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			s.processQueue()
		}
	}
}

func (s *Scheduler) processQueue() {
	s.mu.Lock()
	if s.paused || len(s.queue) == 0 {
		s.mu.Unlock()
		return
	}

	// Sort by priority (lower = higher priority), then by creation time
	s.sortQueue()

	// Dispatch as many jobs as we can
	dispatched := 0
	remaining := make([]*Job, 0)

	for _, job := range s.queue {
		if job.Status != StatusQueued {
			remaining = append(remaining, job)
			continue
		}

		if s.canDispatch(job) {
			s.dispatch(job)
			dispatched++
		} else {
			remaining = append(remaining, job)
		}
	}

	s.queue = remaining
	s.mu.Unlock()

	if dispatched > 0 {
		log.Debug().Int("dispatched", dispatched).Int("queued", len(remaining)).Msg("scheduler tick")
	}
}

func (s *Scheduler) canDispatch(job *Job) bool {
	if s.totalActive >= s.maxConcurrentFleet {
		return false
	}
	if job.TargetServerID != "" {
		if s.activeJobs[job.TargetServerID] >= s.maxConcurrentPerServer {
			return false
		}
	}
	return true
}

func (s *Scheduler) dispatch(job *Job) {
	job.Status = StatusRunning
	now := time.Now()
	job.StartedAt = &now
	s.db.Exec(`UPDATE scheduler_jobs SET status='running', started_at=$1 WHERE id=$2`, now, job.ID)

	s.totalActive++
	if job.TargetServerID != "" {
		s.activeJobs[job.TargetServerID]++
	}

	go func(j *Job) {
		defer func() {
			s.mu.Lock()
			s.totalActive--
			if j.TargetServerID != "" {
				s.activeJobs[j.TargetServerID]--
			}
			s.mu.Unlock()
		}()

		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(j.TimeoutSeconds)*time.Second)
		defer cancel()

		err := s.executor.Execute(ctx, j)
		now := time.Now()
		j.CompletedAt = &now

		if err != nil {
			j.ErrorMessage = err.Error()
			if j.RetryCount < j.MaxRetries {
				j.Status = StatusRetrying
				j.RetryCount++
				s.db.Exec(`UPDATE scheduler_jobs SET status='retrying', retry_count=$1, error_message=$2 WHERE id=$3`, j.RetryCount, j.ErrorMessage, j.ID)
				backoff := time.Duration(1<<uint(j.RetryCount)) * time.Second
				time.Sleep(backoff)

				j.Status = StatusQueued
				s.db.Exec(`UPDATE scheduler_jobs SET status='queued' WHERE id=$1`, j.ID)
				s.mu.Lock()
				s.queue = append(s.queue, j)
				s.mu.Unlock()
				return
			}
			j.Status = StatusFailed
			s.db.Exec(`UPDATE scheduler_jobs SET status='failed', error_message=$1, completed_at=$2 WHERE id=$3`, j.ErrorMessage, now, j.ID)
			log.Error().Err(err).Str("job_id", j.ID).Str("type", string(j.Type)).Msg("job failed")
			return
		}

		j.Status = StatusCompleted
		s.db.Exec(`UPDATE scheduler_jobs SET status='completed', completed_at=$1 WHERE id=$2`, now, j.ID)
		log.Info().Str("job_id", j.ID).Str("type", string(j.Type)).Msg("job completed")
	}(job)
}

func (s *Scheduler) sortQueue() {
	for i := 0; i < len(s.queue); i++ {
		for j := i + 1; j < len(s.queue); j++ {
			if s.queue[i].Priority > s.queue[j].Priority ||
				(s.queue[i].Priority == s.queue[j].Priority && s.queue[i].CreatedAt.After(s.queue[j].CreatedAt)) {
				s.queue[i], s.queue[j] = s.queue[j], s.queue[i]
			}
		}
	}
}

func (s *Scheduler) Cancel(jobID string) error {
	_, err := s.db.Exec(`UPDATE scheduler_jobs SET status='cancelled' WHERE id=$1 AND status IN ('queued','retrying')`, jobID)
	return err
}

func (s *Scheduler) GetJob(jobID string) (*Job, error) {
	var job Job
	err := s.db.Get(&job, `SELECT * FROM scheduler_jobs WHERE id=$1`, jobID)
	return &job, err
}

func (s *Scheduler) ListJobs(status string, limit, offset int) ([]Job, error) {
	if limit == 0 {
		limit = 50
	}
	var jobs []Job
	query := `SELECT * FROM scheduler_jobs`
	args := []interface{}{}
	if status != "" {
		query += ` WHERE status = $1`
		args = append(args, status)
	}
	query += ` ORDER BY created_at DESC LIMIT $` + fmt.Sprintf("%d", len(args)+1) + ` OFFSET $` + fmt.Sprintf("%d", len(args)+2)
	args = append(args, limit, offset)
	err := s.db.Select(&jobs, query, args...)
	return jobs, err
}

func (s *Scheduler) Pause()  { s.mu.Lock(); s.paused = true; s.mu.Unlock() }
func (s *Scheduler) Resume() { s.mu.Lock(); s.paused = false; s.mu.Unlock() }

func (s *Scheduler) QueueLength() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.queue)
}

// DefaultExecutor is a no-op executor for testing.
type DefaultExecutor struct{}

func (e *DefaultExecutor) Execute(ctx context.Context, job *Job) error {
	log.Info().Str("job_id", job.ID).Str("type", string(job.Type)).Msg("executing job")
	time.Sleep(100 * time.Millisecond)
	return nil
}
