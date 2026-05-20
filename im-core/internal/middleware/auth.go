package middleware

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sprinklr/im-core/plugins"
)

// AuthMiddleware handles Authorization header.
// In local mode, authentication is skipped (no user token injected).
// In production, Authorization: Bearer <token> is required.
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		slog.InfoContext(c.Request.Context(), "Auth middleware started",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"authorization_present", authHeader != "",
			"authorization_length", len(authHeader),
		)

		if authHeader == "" {
			slog.ErrorContext(c.Request.Context(), "Auth middleware rejected request: missing Authorization header",
				"method", c.Request.Method,
				"path", c.Request.URL.Path,
			)
			c.AbortWithStatusJSON(http.StatusUnauthorized,
				gin.H{"error": "Authorization header required"})
			return
		}

		const bearerPrefix = "Bearer "
		if !strings.HasPrefix(authHeader, bearerPrefix) {
			slog.ErrorContext(c.Request.Context(), "Auth middleware rejected request: invalid Authorization scheme",
				"method", c.Request.Method,
				"path", c.Request.URL.Path,
			)
			c.AbortWithStatusJSON(http.StatusUnauthorized,
				gin.H{"error": "Authorization header must use Bearer scheme"})
			return
		}

		token := strings.TrimSpace(strings.TrimPrefix(authHeader, bearerPrefix))
		if token == "" {
			slog.ErrorContext(c.Request.Context(), "Auth middleware rejected request: empty bearer token",
				"method", c.Request.Method,
				"path", c.Request.URL.Path,
			)
			c.AbortWithStatusJSON(http.StatusUnauthorized,
				gin.H{"error": "Bearer token cannot be empty"})
			return
		}
		slog.InfoContext(c.Request.Context(), "Auth middleware accepted bearer token",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"token_present", token != "",
			"token_length", len(token),
		)

		c.Request = c.Request.WithContext(
			plugins.ContextWithUserAccessToken(c.Request.Context(), token),
		)

		c.Next()
	}
}
