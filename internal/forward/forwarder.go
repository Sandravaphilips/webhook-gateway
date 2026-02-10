package forward

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"time"
)

var ErrUpstreamFailed = errors.New("Upstream request failed")

type Forwarder struct {
	Client  *http.Client
	Target  string
	Timeout time.Duration
}

func NewForwarder(target string) *Forwarder {
	return &Forwarder{
		Client:  &http.Client{},
		Target:  target,
		Timeout: 5 * time.Second,
	}
}

func (f *Forwarder) Forward(ctx context.Context, method string, body []byte, headers map[string]string) error {
	ctx, cancel := context.WithTimeout(ctx, f.Timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, method, f.Target, bytes.NewReader(body))
	if err != nil {
		return err
	}

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := f.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ErrUpstreamFailed
	}

	return nil
}
