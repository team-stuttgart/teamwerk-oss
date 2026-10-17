package httpx

import (
	"context"
	"net/http"
)

type requestIDKey struct{}

// WithRequestID legt die Request-ID in den Context. Gesetzt wird sie einmal pro
// Request von der äußersten Middleware (internal/audit), gelesen von der
// 5xx-Log-Zeile in WriteError und vom Audit-Eintrag — so führen Header
// X-Request-ID, Server-Log und Aktivitätsprotokoll dieselbe ID.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

// RequestID liefert die Request-ID aus dem Context, "" wenn keine gesetzt ist.
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

func requestID(r *http.Request) string {
	if r == nil {
		return ""
	}
	return RequestID(r.Context())
}
