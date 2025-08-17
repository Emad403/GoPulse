package compiler

import (
	"testing"
)

func TestNewPluginLoader(t *testing.T) {
	loader := NewPluginLoader()

	if loader == nil {
		t.Fatal("NewPluginLoader returned nil")
	}

	if loader.loadedPlugins == nil {
		t.Error("loadedPlugins map not initialized")
	}
}

func TestPluginLoader_UnloadPlugin(t *testing.T) {
	loader := NewPluginLoader()

	// Simulate a loaded plugin
	pluginPath := "/fake/path/plugin.so"
	loader.loadedPlugins[pluginPath] = nil

	err := loader.UnloadPlugin(pluginPath)
	if err != nil {
		t.Errorf("UnloadPlugin failed: %v", err)
	}

	if _, exists := loader.loadedPlugins[pluginPath]; exists {
		t.Error("plugin was not unloaded")
	}
}

func TestPluginLoader_GetLoadedPlugins(t *testing.T) {
	loader := NewPluginLoader()

	// Add some fake plugins
	paths := []string{"/path1/plugin.so", "/path2/plugin.so"}
	for _, path := range paths {
		loader.loadedPlugins[path] = nil
	}

	loadedPaths := loader.GetLoadedPlugins()

	if len(loadedPaths) != len(paths) {
		t.Errorf("expected %d loaded plugins, got %d", len(paths), len(loadedPaths))
	}

	// Check that all paths are present
	pathMap := make(map[string]bool)
	for _, path := range loadedPaths {
		pathMap[path] = true
	}

	for _, expectedPath := range paths {
		if !pathMap[expectedPath] {
			t.Errorf("expected path %s not found in loaded plugins", expectedPath)
		}
	}
}

func TestPluginLoader_UnloadAllPlugins(t *testing.T) {
	loader := NewPluginLoader()

	// Add some fake plugins
	loader.loadedPlugins["/path1/plugin.so"] = nil
	loader.loadedPlugins["/path2/plugin.so"] = nil

	loader.UnloadAllPlugins()

	if len(loader.loadedPlugins) != 0 {
		t.Errorf("expected 0 loaded plugins after UnloadAllPlugins, got %d", len(loader.loadedPlugins))
	}
}

// Note: Testing LoadPlugin with actual plugin compilation would require
// a more complex test setup with actual Go plugin compilation.
// For now, we test the basic functionality and error handling.
