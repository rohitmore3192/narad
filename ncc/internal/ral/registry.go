package ral

import (
	"fmt"
	"sync"
)

type PluginRegistry struct {
	mu      sync.RWMutex
	plugins map[string]Plugin
}

func NewPluginRegistry() *PluginRegistry {
	return &PluginRegistry{plugins: make(map[string]Plugin)}
}

func (pr *PluginRegistry) Register(p Plugin) error {
	pr.mu.Lock()
	defer pr.mu.Unlock()

	if _, exists := pr.plugins[p.Name()]; exists {
		return fmt.Errorf("plugin %s already registered", p.Name())
	}
	pr.plugins[p.Name()] = p
	return nil
}

func (pr *PluginRegistry) Get(name string) (Plugin, error) {
	pr.mu.RLock()
	defer pr.mu.RUnlock()

	p, ok := pr.plugins[name]
	if !ok {
		return nil, fmt.Errorf("plugin %s not found", name)
	}
	return p, nil
}

func (pr *PluginRegistry) List() []Plugin {
	pr.mu.RLock()
	defer pr.mu.RUnlock()

	result := make([]Plugin, 0, len(pr.plugins))
	for _, p := range pr.plugins {
		result = append(result, p)
	}
	return result
}

func (pr *PluginRegistry) ListByCategory(cat PluginCategory) []Plugin {
	pr.mu.RLock()
	defer pr.mu.RUnlock()

	var result []Plugin
	for _, p := range pr.plugins {
		if p.Category() == cat {
			result = append(result, p)
		}
	}
	return result
}

func (pr *PluginRegistry) GetByCapability(cap Capability) []Plugin {
	pr.mu.RLock()
	defer pr.mu.RUnlock()

	var result []Plugin
	for _, p := range pr.plugins {
		for _, c := range p.Capabilities() {
			if c == cap {
				result = append(result, p)
				break
			}
		}
	}
	return result
}

func (pr *PluginRegistry) ResolveRuntime(runtimeType string) (Plugin, error) {
	pr.mu.RLock()
	defer pr.mu.RUnlock()

	// Try exact match first
	for _, p := range pr.plugins {
		if p.Category() == CategoryRuntime && p.Name() == runtimeType {
			return p, nil
		}
	}

	return nil, fmt.Errorf("no runtime plugin found for %s", runtimeType)
}

func (pr *PluginRegistry) DetectRuntime(projectPath string) (Plugin, *RuntimeInfo, error) {
	pr.mu.RLock()
	defer pr.mu.RUnlock()

	for _, p := range pr.plugins {
		if p.Category() != CategoryRuntime {
			continue
		}
		if p.CanManage(projectPath) {
			info, err := p.DetectRuntime(projectPath)
			if err != nil {
				continue
			}
			return p, info, nil
		}
	}

	return nil, nil, fmt.Errorf("no compatible runtime plugin found for %s", projectPath)
}

func (pr *PluginRegistry) ResolveDatabase(engine string) (Plugin, error) {
	pr.mu.RLock()
	defer pr.mu.RUnlock()

	for _, p := range pr.plugins {
		if p.Category() == CategoryDatabase && p.Name() == engine {
			return p, nil
		}
	}
	return nil, fmt.Errorf("no database plugin found for %s", engine)
}

func (pr *PluginRegistry) Count() int {
	pr.mu.RLock()
	defer pr.mu.RUnlock()
	return len(pr.plugins)
}
