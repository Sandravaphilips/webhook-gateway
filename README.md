# webhook-gateway
A small webhook security gateway written in Go, built while learning the language.
This service sits in front of your backend, verifies incoming webhooks, and forwards only trusted requests.

## What it does
- Verifies HMAC signatures

- Rejects old or replayed requests

- Applies per-provider rate limiting

- Forwards only trusted webhooks upstream

- Adds request IDs and logs

## Request flow
```
→ Request ID assignment, if none
→ Body size check
→ Rate limit
→ Timestamp validation
→ Signature verification
→ Forward to upstream service
```

## Running locally
Set the required environment variables
```
export WEBHOOK_SECRET=your_secret
export UPSTREAM_URL=http://localhost:3000
go run cmd/gateway/main.go
```

Send a webhook
```
TS=$(date +%s)
SIG=$(printf "%s.%s" "$TS" '{"event":"payments"}' | \
openssl dgst -sha256 -hmac your_secret | cut -d " " -f2)

curl -X POST http://localhost:8080/webhooks/stripe \
  -H "X-Timestamp: $TS" \
  -H "X-Signature: $SIG" \
  --data-binary '{"event":"payments"}'
```



