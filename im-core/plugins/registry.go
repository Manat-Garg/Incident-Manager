package plugins

// PluginRegistry is the minimal interface exposing plugin lookup
// used by background workers and other non-HTTP consumers.
// Keep this interface small to avoid coupling to server-layer types.
type PluginRegistry interface {
	GetTicketingPlugin() (TicketingPlugin, error)
	GetBridgePlugin(provider string) (BridgePlugin, error)
	GetNotifierPlugin() (NotifierPlugin, error)
	GetSummaryPlugin() (SummaryPlugin, error)
	GetUsersPlugin() (UsersPlugin, error)
	GetDirectoryPlugin() (DirectoryPlugin, error)
}
