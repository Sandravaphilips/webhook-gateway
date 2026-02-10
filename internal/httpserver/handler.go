package httpserver

import (
	"net/http"

	"github.com/Sandravaphilips/webhook-gateway/internal/forward"
	"github.com/Sandravaphilips/webhook-gateway/internal/logging"
	"github.com/Sandravaphilips/webhook-gateway/pkg/webhook"
)

const maxBodySize = 1 * 1024 * 1024 // 1 MB

type WebhookHandlerDeps struct {
	Forwarder *forward.Forwarder
	Logger    *logging.Logger
}

func WebhookHandler(deps WebhookHandlerDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		ctx := r.Context()
		body, _ := webhook.BodyFromContext(ctx)
		requestID, _ := webhook.RequestIDFromContext(ctx)
		provider := r.PathValue("provider")

		err := deps.Forwarder.Forward(ctx, r.Method, body, map[string]string{
			"X-Webhook-Provider": provider,
			"X-Webhook-Verified": "true",
		})

		if err != nil {
			deps.Logger.Error("forwarding_failed", map[string]any{"request_id": requestID, "provider": provider, "error": err.Error()})
			http.Error(w, "Upstream service error", http.StatusBadGateway)

			return
		}

		deps.Logger.Info("forwarding_succeeded", map[string]any{"request_id": requestID, "provider": provider, "body_size": len(body)})

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Ok"))
	}
}
