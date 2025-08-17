package compiler

import (
	"fmt"
	"plugin"
	"sync"

	"golang-load-tester/internal"
)

// PluginLoader handles loading and managing compiled plugins
type PluginLoader struct {
	loadedPlugins map[string]*plugin.Plugin
	mutex         sync.RWMutex
}

// NewPluginLoader creates a new plugin loader
func NewPluginLoader() *PluginLoader {
	return &PluginLoader{
		loadedPlugins: make(map[string]*plugin.Plugin),
	}
}

// LoadPlugin loads a compiled plugin and returns a RequestFunction instance
func (pl *PluginLoader) LoadPlugin(pluginPath string) (internal.RequestFunction, error) {
	pl.mutex.Lock()
	defer pl.mutex.Unlock()

	// Check if plugin is already loaded
	if p, exists := pl.loadedPlugins[pluginPath]; exists {
		return pl.createRequestFunction(p)
	}

	// Load the plugin
	p, err := plugin.Open(pluginPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open plugin: %w", err)
	}

	// Store the loaded plugin
	pl.loadedPlugins[pluginPath] = p

	return pl.createRequestFunction(p)
}

// createRequestFunction creates a RequestFunction instance from a loaded plugin
func (pl *PluginLoader) createRequestFunction(p *plugin.Plugin) (internal.RequestFunction, error) {
	// Look up the NewRequestFunction symbol
	symbol, err := p.Lookup("NewRequestFunction")
	if err != nil {
		return nil, fmt.Errorf("NewRequestFunction symbol not found: %w", err)
	}

	// Type assert to the expected function signature
	newFunc, ok := symbol.(func() internal.RequestFunction)
	if !ok {
		return nil, fmt.Errorf("NewRequestFunction has incorrect signature")
	}

	// Create and return the RequestFunction instance
	requestFunc := newFunc()
	if requestFunc == nil {
		return nil, fmt.Errorf("NewRequestFunction returned nil")
	}

	return requestFunc, nil
}

// UnloadPlugin removes a plugin from the loaded plugins map
func (pl *PluginLoader) UnloadPlugin(pluginPath string) error {
	pl.mutex.Lock()
	defer pl.mutex.Unlock()

	delete(pl.loadedPlugins, pluginPath)
	return nil
}

// GetLoadedPlugins returns a list of currently loaded plugin paths
func (pl *PluginLoader) GetLoadedPlugins() []string {
	pl.mutex.RLock()
	defer pl.mutex.RUnlock()

	paths := make([]string, 0, len(pl.loadedPlugins))
	for path := range pl.loadedPlugins {
		paths = append(paths, path)
	}
	return paths
}

// UnloadAllPlugins removes all loaded plugins
func (pl *PluginLoader) UnloadAllPlugins() {
	pl.mutex.Lock()
	defer pl.mutex.Unlock()

	pl.loadedPlugins = make(map[string]*plugin.Plugin)
}
