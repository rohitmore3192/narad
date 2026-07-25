package ral

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/rs/zerolog/log"
)

type Detector struct {
	registry *PluginRegistry
}

func NewDetector(registry *PluginRegistry) *Detector {
	return &Detector{registry: registry}
}

func (d *Detector) Detect(projectPath string) (Plugin, *RuntimeInfo, error) {
	absPath, err := filepath.Abs(projectPath)
	if err != nil {
		return nil, nil, fmt.Errorf("resolve path: %w", err)
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return nil, nil, fmt.Errorf("access project path: %w", err)
	}
	if !info.IsDir() {
		return nil, nil, fmt.Errorf("project path must be a directory")
	}

	plugin, runtimeInfo, err := d.registry.DetectRuntime(absPath)
	if err != nil {
		return nil, nil, fmt.Errorf("detect runtime: %w", err)
	}

	log.Info().Str("path", absPath).Str("runtime", runtimeInfo.Runtime).Str("framework", runtimeInfo.Framework).Msg("runtime detected")

	return plugin, runtimeInfo, nil
}

func (d *Detector) QuickDetect(projectPath string) (*RuntimeInfo, error) {
	_, info, err := d.Detect(projectPath)
	return info, err
}

func (d *Detector) ScanDirectory(rootPath string) ([]RuntimeInfo, error) {
	var results []RuntimeInfo

	err := filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		if !info.IsDir() {
			return nil
		}

		// Skip node_modules, vendor, etc.
		base := filepath.Base(path)
		if base == "node_modules" || base == "vendor" || base == ".git" ||
			base == "bin" || base == "obj" || base == "__pycache__" ||
			strings.HasPrefix(base, ".") {
			return filepath.SkipDir
		}

		// Quick check: does this directory look like a project root?
		if d.isProjectRoot(path) {
			_, runtimeInfo, err := d.registry.DetectRuntime(path)
			if err == nil {
				results = append(results, *runtimeInfo)
				return filepath.SkipDir // Don't recurse into detected projects
			}
		}

		return nil
	})

	return results, err
}

func (d *Detector) isProjectRoot(path string) bool {
	indicators := []string{
		"package.json", ".csproj", "pom.xml", "build.gradle",
		"go.mod", "Cargo.toml", "composer.json",
		"requirements.txt", "pyproject.toml", "Pipfile",
		"Dockerfile", "docker-compose.yml",
	}

	for _, indicator := range indicators {
		if _, err := os.Stat(filepath.Join(path, indicator)); err == nil {
			return true
		}
	}

	return false
}

// FileExists checks if a file exists relative to the project directory.
func FileExists(projectPath, filename string) bool {
	_, err := os.Stat(filepath.Join(projectPath, filename))
	return err == nil
}

// ReadFile reads the contents of a file relative to the project directory.
func ReadFile(projectPath, filename string) (string, error) {
	data, err := os.ReadFile(filepath.Join(projectPath, filename))
	if err != nil {
		return "", err
	}
	return string(data), nil
}
