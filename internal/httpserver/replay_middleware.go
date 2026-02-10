package httpserver

import (
	"net/http"

	"github.com/Sandravaphilips/webhook-gateway/internal/logging"
	"github.com/Sandravaphilips/webhook-gateway/internal/replay"
	"github.com/Sandravaphilips/webhook-gateway/pkg/webhook"
)

func TimestampReplayProtectionMiddleware(validator *replay.TimeStampValidator, logger *logging.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			timestamp := r.Header.Get(validator.Header)

			if err := validator.Validate(timestamp); err != nil {
				provider := r.PathValue("provider")
				requestID, _ := webhook.RequestIDFromContext(r.Context())

				logger.Warn(
					"replay_attack_detected",
					map[string]any{
						"request_id": requestID,
						"provider":   provider,
						"timestamp":  timestamp,
						"error":      err.Error(),
					},
				)
				http.Error(w, "Invalid or expired timestamp", http.StatusUnauthorized)

				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
