package httpserver

import (
	"net/http"

	"github.com/Sandravaphilips/webhook-gateway/internal/logging"
	"github.com/Sandravaphilips/webhook-gateway/internal/ratelimit"
	"github.com/Sandravaphilips/webhook-gateway/pkg/webhook"
)

func RateLimitMiddleware(store *ratelimit.Store, logger *logging.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			provider := r.PathValue("provider")
			limiter := store.GetLimiter(provider)

			if !limiter.Allow() {
				requestID, _ := webhook.RequestIDFromContext(r.Context())

				logger.Warn("rate_limit_exceeded", map[string]any{"request_id": requestID, "provider": provider})
				http.Error(w, "Too Many Requests", http.StatusTooManyRequests)

				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
