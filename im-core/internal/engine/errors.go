package engine

import "fmt"

// ErrPluginAlreadyRegistered is returned when trying to register a plugin that already exists.
func ErrPluginAlreadyRegistered(name string) error {
	return fmt.Errorf("plugin %q is already registered", name)
}

// ErrPluginNotFound is returned when a requested plugin is not found.
func ErrPluginNotFound(provider string) error {
	return fmt.Errorf("plugin for provider %q not found", provider)
}
