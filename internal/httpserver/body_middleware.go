package httpserver

import (
	"bytes"
	"io"
	"net/http"

	"github.com/Sandravaphilips/webhook-gateway/internal/logging"
	"github.com/Sandravaphilips/webhook-gateway/pkg/webhook"
)

func BodyReaderMiddleware(logger *logging.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)
			defer r.Body.Close()

			ctx := r.Context()
			requestID, _ := webhook.RequestIDFromContext(ctx)

			body, err := io.ReadAll(r.Body)
			if err != nil {
				logger.Warn("invalid_request_body", map[string]any{"request_id": requestID})
				http.Error(w, "Invalid request body", http.StatusBadRequest)

				return
			}

			ctx = webhook.WithBody(ctx, body)
			r = r.WithContext(ctx)
			r.Body = io.NopCloser(bytes.NewReader(body))

			logger.Info("request_body_read", map[string]any{"request_id": requestID, "body_size": len(body)})

			next.ServeHTTP(w, r)
		})
	}
}
