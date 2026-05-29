package middleware

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sprinklr/im-core/internal/authz"
)

func RequirePermission(permission string) gin.HandlerFunc {

	return func(c *gin.Context) {

		slog.Info("RBAC middleware HIT", "permission", permission)

		groupsAny, exists := c.Get("user_groups")
		if !exists {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "authorization context missing",
			})
			return
		}

		// - SAFE assertion
		groups, ok := groupsAny.([]string)
		if !ok {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": "malformed auth context",
			})
			return
		}

		if !authz.HasPermission(groups, permission) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "permission denied",
			})
			return
		}

		slog.Info("RBAC check",
			"groups", groups,
			"permission", permission,
		)

		c.Next()
	}
}
