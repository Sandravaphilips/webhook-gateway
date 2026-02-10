package verify

import "net/http"

type Verifier interface {
	Verify(r *http.Request, body []byte) error
}
