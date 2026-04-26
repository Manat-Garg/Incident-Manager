package logger

import (
	"context"
	"log/slog"
	"os"
	// "golang-service/internal/utils"
)

type ContextHandler struct {
	slog.Handler
}

// Handle overrides the default Handle method to add context values.
// This includes user context (user_id, tenant_id, etc.) and trace correlation
// (trace_id, span_id) for distributed tracing log correlation.
func (h *ContextHandler) Handle(ctx context.Context, r slog.Record) error {
	// if trace_id, ok := ctx.Value(utils.TRACE_ID).(string); ok {
	// 	r.AddAttrs(slog.String("trace_id", trace_id))
	// }
	// if span_id, ok := ctx.Value(utils.SPAN_ID).(string); ok {
	// 	r.AddAttrs(slog.String("span_id", span_id))
	// }

	// // Add user context fields
	// if user_id, ok := ctx.Value(utils.USER_ID).(string); ok {
	// 	r.AddAttrs(slog.String("user_id", user_id))
	// }
	// if tenant_id, ok := ctx.Value(utils.TENANT_ID).(string); ok {
	// 	r.AddAttrs(slog.String("tenant_id", tenant_id))
	// }
	// if client_id, ok := ctx.Value(utils.CLIENT_ID).(string); ok {
	// 	r.AddAttrs(slog.String("client_id", client_id))
	// }
	// if environment, ok := ctx.Value(utils.ENVIRONMENT).(string); ok {
	// 	r.AddAttrs(slog.String("environment", environment))
	// }
	return h.Handler.Handle(ctx, r)
}

func GetSLogger() *slog.Logger {
	baseHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{AddSource: true})
	customHandler := &ContextHandler{Handler: baseHandler}
	return slog.New(customHandler)
}

func SetDefaultLogger() {
	slog.SetDefault(GetSLogger())
}
