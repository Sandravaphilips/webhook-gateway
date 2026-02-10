package verify

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
)

var ErrInvalidSignature = errors.New("Invalid signature")

type HMACVerifier struct {
	Secret          []byte
	SignatureHeader string
	TimeStampHeader string
}

func (v *HMACVerifier) Verify(r *http.Request, body []byte) error {
	if len(v.Secret) == 0 {
		return errors.New("Webhook not configured")
	}

	signature := r.Header.Get(v.SignatureHeader)
	timestamp := r.Header.Get(v.TimeStampHeader)

	if signature == "" || timestamp == "" {
		return ErrInvalidSignature
	}

	signedPayload := buildSignedPayload(timestamp, body)

	expectedSignature := computeHMAC(signedPayload, v.Secret)

	receivedSignature, err := hex.DecodeString(signature)
	if err != nil {
		return ErrInvalidSignature
	}

	if !hmac.Equal(receivedSignature, expectedSignature) {
		return ErrInvalidSignature
	}

	return nil
}

func buildSignedPayload(timestamp string, body []byte) []byte {
	payload := make([]byte, 0, len(timestamp)+1+len(body))
	payload = append(payload, timestamp...)
	payload = append(payload, '.')
	payload = append(payload, body...)

	return payload
}

func computeHMAC(message, secret []byte) []byte {
	mac := hmac.New(sha256.New, secret)
	mac.Write(message)

	return mac.Sum(nil)
}
