package plugins

import "context"

type userAccessTokenContextKey struct{}

// ContextWithUserAccessToken stores the incoming user access token in context.
func ContextWithUserAccessToken(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, userAccessTokenContextKey{}, token)
}

// UserAccessTokenFromContext returns the user access token from context.
func UserAccessTokenFromContext(ctx context.Context) string {
	token, _ := ctx.Value(userAccessTokenContextKey{}).(string)
	return token
}
