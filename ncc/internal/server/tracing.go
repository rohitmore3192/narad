package server

import (
	"context"
	"net/http"
	"time"

	"github.com/rs/zerolog/log"
)

// TraceID and SpanID for request tracing
type TraceContext struct {
	TraceID string
	SpanID  string
	Started time.Time
}

type contextKey string

const traceContextKey contextKey = "narad_trace"

// GetTrace returns trace context from request
func GetTrace(r *http.Request) *TraceContext {
	if tc, ok := r.Context().Value(traceContextKey).(*TraceContext); ok {
		return tc
	}
	return &TraceContext{TraceID: "unknown", SpanID: "unknown", Started: time.Now()}
}

// TracingMiddleware injects trace IDs into every request
func TracingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		traceID := r.Header.Get("X-Trace-ID")
		if traceID == "" {
			traceID = generateUUID()
		}
		spanID := generateUUID()

		tc := &TraceContext{
			TraceID: traceID,
			SpanID:  spanID,
			Started: time.Now(),
		}

		ctx := context.WithValue(r.Context(), traceContextKey, tc)
		r = r.WithContext(ctx)

		w.Header().Set("X-Trace-ID", traceID)
		w.Header().Set("X-Span-ID", spanID)

		start := time.Now()
		next.ServeHTTP(w, r)

		duration := time.Since(start)
		if duration > 500*time.Millisecond {
			log.Warn().
				Str("trace_id", traceID).
				Str("method", r.Method).
				Str("path", r.URL.Path).
				Dur("duration", duration).
				Msg("slow request")
		}
	})
}

// TraceContextPropagation adds trace headers to outgoing requests
func PropagateTrace(ctx context.Context, header http.Header) {
	if tc, ok := ctx.Value(traceContextKey).(*TraceContext); ok {
		header.Set("X-Trace-ID", tc.TraceID)
		header.Set("X-Span-ID", tc.SpanID)
	}
}
