package httpserver

import (
	"net/http"

	"github.com/Sandravaphilips/webhook-gateway/internal/logging"
	"github.com/Sandravaphilips/webhook-gateway/internal/verify"
	"github.com/Sandravaphilips/webhook-gateway/pkg/webhook"
)

func SignatureVerificationMiddleware(verifier verify.Verifier, logger *logging.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, ok := webhook.BodyFromContext(r.Context())

			if !ok {
				http.Error(w, "Request body not found", http.StatusInternalServerError)
				return
			}

			if err := verifier.Verify(r, body); err != nil {
				provider := r.PathValue("provider")
				requestID, _ := webhook.RequestIDFromContext(r.Context())

				logger.Warn(
					"signature_verification_failed",
					map[string]any{
						"request_id": requestID,
						"provider":   provider,
						"error":      err.Error(),
					},
				)
				http.Error(w, "Unauthorized", http.StatusUnauthorized)

				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
