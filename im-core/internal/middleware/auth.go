package middleware

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sprinklr/im-core/plugins"
)

// AuthMiddleware handles Authorization header. It expects a Bearer token, validates it, and extracts user claims.

type Claims struct {
	OID    string
	Email  string
	Name   string
	Groups []string
}

type ClaimsParser func(token string) (*Claims, error)

func AuthMiddleware(parse ClaimsParser) gin.HandlerFunc {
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

		//(parse Entra claims for RBAC & audit)
		claims, err := parse(token)
		if err != nil {
			slog.ErrorContext(c.Request.Context(),
				"Auth middleware rejected request: invalid token claims",
				"error", err,
			)
			c.AbortWithStatusJSON(http.StatusUnauthorized,
				gin.H{"error": "invalid token claims"})
			return
		}

		c.Set("user_oid", claims.OID)
		c.Set("user_email", claims.Email)
		c.Set("user_groups", claims.Groups)

		// Display name comes from the verified token claim ONLY. We intentionally
		// do NOT fall back to a client-supplied header (e.g. X-User-Display-Name):
		// user_name is persisted as RCA.ApprovedByName and written into timeline
		// messages, so accepting a client value would let a caller spoof the
		// display name on an approval/audit record. When the claim is absent,
		// user_name is left empty and downstream code falls back to the
		// authenticated email.
		userName := claims.Name
		c.Set("user_name", userName)

		// - DEBUG LEVEL: Don't log PII (user_email) at INFO level
		slog.DebugContext(c.Request.Context(),
			"Injected user claims",
			"user_oid", claims.OID,
			"user_email", claims.Email,
			"user_name", userName,
			"user_groups", claims.Groups,
		)

		c.Next()
	}
}
