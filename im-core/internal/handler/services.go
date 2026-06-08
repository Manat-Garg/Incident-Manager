package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sprinklr/im-core/internal/engine"
)

func getServices(c *gin.Context, registry *engine.PluginRegistry) {
	plugin, err := registry.GetServiceDiscoveryPlugin()
	if err != nil {
		// No plugin registered — return empty list so the UI falls back to defaults.
		c.JSON(http.StatusOK, []string{})
		return
	}

	services, err := plugin.ListServices(c.Request.Context())
	if err != nil {
		slog.Warn("service discovery plugin failed", "error", err)
		c.JSON(http.StatusOK, []string{})
		return
	}

	c.JSON(http.StatusOK, services)
}
