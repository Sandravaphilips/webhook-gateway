package httpserver

import (
	"net/http"

	"github.com/Sandravaphilips/webhook-gateway/internal/logging"
	"github.com/Sandravaphilips/webhook-gateway/pkg/webhook"
	"github.com/google/uuid"
)

func RequestIDMiddleware(logger *logging.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestID := r.Header.Get("X-Request-ID")
			if requestID == "" {
				requestID = uuid.NewString()
			}

			logger.Info("request_received", map[string]any{"request_id": requestID, "path": r.URL.Path})

			ctx := r.Context()
			ctx = webhook.WithRequestID(ctx, requestID)
			r = r.WithContext(ctx)

			w.Header().Set("X-Request-ID", requestID)

			next.ServeHTTP(w, r)
		})
	}
}
