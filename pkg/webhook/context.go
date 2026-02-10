package webhook

import "context"

type bodyKeyType struct{}
type requestIDKeyType struct{}

var bodyKey = bodyKeyType{}
var requestIDKey = requestIDKeyType{}

func WithBody(ctx context.Context, body []byte) context.Context {
	return context.WithValue(ctx, bodyKey, body)
}

func BodyFromContext(ctx context.Context) ([]byte, bool) {
	body, ok := ctx.Value(bodyKey).([]byte)

	return body, ok

}

func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

func RequestIDFromContext(ctx context.Context) (string, bool) {
	requestID, ok := ctx.Value(requestIDKey).(string)

	return requestID, ok
}
