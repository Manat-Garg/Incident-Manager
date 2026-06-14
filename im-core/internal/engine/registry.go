package engine

import (
	"fmt"
	"sync"

	"github.com/sprinklr/im-core/plugins"
)

// PluginRegistry manages the ticketing plugin.
// Only one ticketing plugin can be registered.
type PluginRegistry struct {
	ticketingPlugin        plugins.TicketingPlugin
	notifierPlugin         plugins.NotifierPlugin
	serviceDiscoveryPlugin plugins.ServiceDiscoveryPlugin
	usersPlugin            plugins.UsersPlugin
	directoryPlugin        plugins.DirectoryPlugin
	summaryPlugin          plugins.SummaryPlugin

	bridgePlugins   map[string]plugins.BridgePlugin
	governanceRules map[string]plugins.GovernanceRule

	mu sync.RWMutex
}

// NewPluginRegistry creates a new plugin registry.
func NewPluginRegistry() *PluginRegistry {
	return &PluginRegistry{
		bridgePlugins:   map[string]plugins.BridgePlugin{},
		governanceRules: map[string]plugins.GovernanceRule{},
	}
}

// RegisterTicketingPlugin registers the ticketing plugin.
// Only one plugin is allowed.
func (pr *PluginRegistry) RegisterTicketingPlugin(
	plugin plugins.TicketingPlugin,
) error {
	pr.mu.Lock()
	defer pr.mu.Unlock()

	pr.ticketingPlugin = plugin
	return nil
}

// RegisterNotifierPlugin registers a notifier plugin (only one supported).
func (pr *PluginRegistry) RegisterNotifierPlugin(p plugins.NotifierPlugin) error {
	pr.mu.Lock()
	defer pr.mu.Unlock()

	pr.notifierPlugin = p
	return nil
}

// GetNotifierPlugin returns the registered notifier plugin.
func (pr *PluginRegistry) GetNotifierPlugin() (plugins.NotifierPlugin, error) {
	pr.mu.RLock()
	defer pr.mu.RUnlock()

	if pr.notifierPlugin == nil {
		return nil, fmt.Errorf("notifier plugin not registered")
	}

	return pr.notifierPlugin, nil
}

// RegisterServiceDiscoveryPlugin registers the service discovery plugin.
func (pr *PluginRegistry) RegisterServiceDiscoveryPlugin(p plugins.ServiceDiscoveryPlugin) error {
	pr.mu.Lock()
	defer pr.mu.Unlock()

	pr.serviceDiscoveryPlugin = p
	return nil
}

// GetServiceDiscoveryPlugin returns the registered service discovery plugin.
func (pr *PluginRegistry) GetServiceDiscoveryPlugin() (plugins.ServiceDiscoveryPlugin, error) {
	pr.mu.RLock()
	defer pr.mu.RUnlock()

	if pr.serviceDiscoveryPlugin == nil {
		return nil, fmt.Errorf("service discovery plugin not registered")
	}

	return pr.serviceDiscoveryPlugin, nil
}

// GetTicketingPlugin returns the registered ticketing plugin.
func (pr *PluginRegistry) GetTicketingPlugin() (plugins.TicketingPlugin, error) {
	pr.mu.RLock()
	defer pr.mu.RUnlock()

	if pr.ticketingPlugin == nil {
		return nil, fmt.Errorf("Ticketing Plugin Not Found")
	}

	return pr.ticketingPlugin, nil
}

// RegisterBridgePlugin registers a bridge plugin by its provider name.
func (pr *PluginRegistry) RegisterBridgePlugin(plugin plugins.BridgePlugin) error {
	pr.mu.Lock()
	defer pr.mu.Unlock()

	name := plugin.Name()
	if _, exists := pr.bridgePlugins[name]; exists {
		return ErrPluginAlreadyRegistered(name)
	}

	pr.bridgePlugins[name] = plugin
	return nil
}

// RegisterGovernanceRule registers a governance rule by name.
func (pr *PluginRegistry) RegisterGovernanceRule(rule plugins.GovernanceRule) error {
	pr.mu.Lock()
	defer pr.mu.Unlock()

	name := rule.Name()
	if name == "" {
		return fmt.Errorf("governance rule name is required")
	}

	if _, exists := pr.governanceRules[name]; exists {
		return fmt.Errorf("governance rule already registered: %s", name)
	}

	pr.governanceRules[name] = rule
	return nil
}

// GetGovernanceRule retrieves a governance rule by name.
func (pr *PluginRegistry) GetGovernanceRule(name string) (plugins.GovernanceRule, error) {
	pr.mu.RLock()
	defer pr.mu.RUnlock()

	if name == "" {
		return nil, fmt.Errorf("governance rule name is required")
	}

	rule, exists := pr.governanceRules[name]
	if !exists {
		return nil, fmt.Errorf("governance rule not registered: %s", name)
	}

	return rule, nil
}

// GetBridgePlugin retrieves a bridge plugin by provider name.
func (pr *PluginRegistry) GetBridgePlugin(provider string) (plugins.BridgePlugin, error) {
	pr.mu.RLock()
	defer pr.mu.RUnlock()

	plugin, exists := pr.bridgePlugins[provider]
	if !exists {
		return nil, ErrPluginNotFound(provider)
	}

	return plugin, nil
}

// ListBridgePlugins returns all registered bridge plugin names.
func (pr *PluginRegistry) ListBridgePlugins() []string {
	pr.mu.RLock()
	defer pr.mu.RUnlock()

	names := make([]string, 0, len(pr.bridgePlugins))
	for name := range pr.bridgePlugins {
		names = append(names, name)
	}
	return names
}

func (pr *PluginRegistry) RegisterUsersPlugin(plugin plugins.UsersPlugin) error {
	pr.mu.Lock()
	defer pr.mu.Unlock()

	pr.usersPlugin = plugin
	return nil
}

func (pr *PluginRegistry) GetUsersPlugin() (plugins.UsersPlugin, error) {
	pr.mu.RLock()
	defer pr.mu.RUnlock()

	if pr.usersPlugin == nil {
		return nil, fmt.Errorf("users plugin not registered")
	}

	return pr.usersPlugin, nil
}

// RegisterDirectoryPlugin registers the Directory plugin for Entra ID operations.
func (pr *PluginRegistry) RegisterDirectoryPlugin(plugin plugins.DirectoryPlugin) error {
	pr.mu.Lock()
	defer pr.mu.Unlock()

	pr.directoryPlugin = plugin
	return nil
}

// GetDirectoryPlugin returns the registered Directory plugin.
func (pr *PluginRegistry) GetDirectoryPlugin() (plugins.DirectoryPlugin, error) {
	pr.mu.RLock()
	defer pr.mu.RUnlock()

	if pr.directoryPlugin == nil {
		return nil, fmt.Errorf("directory plugin not registered")
	}

	return pr.directoryPlugin, nil

}

func (pr *PluginRegistry) RegisterSummaryPlugin(p plugins.SummaryPlugin) error {
	pr.mu.Lock()
	defer pr.mu.Unlock()

	pr.summaryPlugin = p
	return nil
}

func (pr *PluginRegistry) GetSummaryPlugin() (plugins.SummaryPlugin, error) {
	pr.mu.RLock()
	defer pr.mu.RUnlock()

	if pr.summaryPlugin == nil {
		return nil, fmt.Errorf("summary plugin not registered")
	}

	return pr.summaryPlugin, nil
}
