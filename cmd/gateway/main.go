package main

import (
	"log"
	"net/http"
	"time"

	"github.com/Sandravaphilips/webhook-gateway/internal/config"
	"github.com/Sandravaphilips/webhook-gateway/internal/forward"
	"github.com/Sandravaphilips/webhook-gateway/internal/httpserver"
	"github.com/Sandravaphilips/webhook-gateway/internal/logging"
	"github.com/Sandravaphilips/webhook-gateway/internal/ratelimit"
	"github.com/Sandravaphilips/webhook-gateway/internal/replay"
	"github.com/Sandravaphilips/webhook-gateway/internal/verify"
)

func main() {
	var handler http.Handler

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	verifier := &verify.HMACVerifier{
		Secret:          []byte(cfg.WebhookSecret),
		SignatureHeader: "X-Signature",
		TimeStampHeader: "X-Timestamp",
	}

	validator := &replay.TimeStampValidator{
		Now:    time.Now,
		Header: "X-Timestamp",
		Window: 5 * time.Minute,
	}

	rateLimiterStore := ratelimit.NewStore()
	forwarder := forward.NewForwarder(cfg.UpstreamURL)
	logger := logging.NewLogger()
	mux := http.NewServeMux()

	handler = httpserver.WebhookHandler(
		httpserver.WebhookHandlerDeps{
			Forwarder: forwarder,
			Logger:    logger,
		},
	)
	handler = httpserver.SignatureVerificationMiddleware(verifier, logger)(handler)
	handler = httpserver.TimestampReplayProtectionMiddleware(validator, logger)(handler)
	handler = httpserver.RateLimitMiddleware(rateLimiterStore, logger)(handler)
	handler = httpserver.BodyReaderMiddleware(logger)(handler)
	handler = httpserver.RequestIDMiddleware(logger)(handler)

	mux.Handle("/webhooks/{provider}", handler)

	server := &httpserver.Server{
		Addr:    ":" + cfg.Port,
		Handler: mux,
	}

	if err := server.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
