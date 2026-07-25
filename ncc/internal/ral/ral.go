package ral

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type RuntimeAbstractionLayer struct {
	registry *PluginRegistry
	detector *Detector
	db       *sqlx.DB
}

func New(db *sqlx.DB) *RuntimeAbstractionLayer {
	reg := NewPluginRegistry()
	det := NewDetector(reg)

	return &RuntimeAbstractionLayer{
		registry: reg,
		detector: det,
		db:       db,
	}
}

func (ral *RuntimeAbstractionLayer) Registry() *PluginRegistry {
	return ral.registry
}

func (ral *RuntimeAbstractionLayer) Detector() *Detector {
	return ral.detector
}

func (ral *RuntimeAbstractionLayer) RegisterPlugin(p Plugin) error {
	if err := ral.registry.Register(p); err != nil {
		return fmt.Errorf("register plugin %s: %w", p.Name(), err)
	}
	log.Info().Str("plugin", p.Name()).Str("category", string(p.Category())).Msg("plugin registered")
	return nil
}

func (ral *RuntimeAbstractionLayer) Deploy(ctx context.Context, projectPath string, manifest EntityManifest) (*DeployResult, error) {
	plugin, runtimeInfo, err := ral.detector.Detect(projectPath)
	if err != nil {
		return nil, fmt.Errorf("detect: %w", err)
	}

	if manifest.Runtime == "" {
		manifest.Runtime = runtimeInfo.Runtime
	}
	if manifest.Framework == "" {
		manifest.Framework = runtimeInfo.Framework
	}

	entity, err := plugin.Create(ctx, manifest)
	if err != nil {
		return nil, fmt.Errorf("create entity: %w", err)
	}

	req := DeployRequest{
		Version:  "latest",
		Strategy: manifest.Deployment.Strategy,
	}

	result, err := entity.Deploy(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("deploy: %w", err)
	}

	log.Info().Str("entity", entity.Name()).Str("runtime", runtimeInfo.Runtime).Str("version", result.Version).Msg("entity deployed via RAL")

	return result, nil
}

func (ral *RuntimeAbstractionLayer) GetEntity(ctx context.Context, pluginName string, manifest EntityManifest) (ManagedEntity, error) {
	plugin, err := ral.registry.Get(pluginName)
	if err != nil {
		return nil, err
	}
	return plugin.Create(ctx, manifest)
}

func (ral *RuntimeAbstractionLayer) ScanServer(projectRoots []string) ([]RuntimeInfo, error) {
	var allResults []RuntimeInfo
	for _, root := range projectRoots {
		results, err := ral.detector.ScanDirectory(root)
		if err != nil {
			log.Warn().Err(err).Str("root", root).Msg("scan directory failed")
			continue
		}
		allResults = append(allResults, results...)
	}
	return allResults, nil
}
