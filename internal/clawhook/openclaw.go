package clawhook

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
)

type Forwarder interface {
	Forward(ctx context.Context, payload []byte) error
}

type OpenClawClient struct {
	hookURL   string
	hookToken string
	client    *http.Client
}

func NewOpenClawClient(cfg Config) *OpenClawClient {
	return &OpenClawClient{
		hookURL:   cfg.OpenClawHookURL,
		hookToken: cfg.OpenClawHookToken,
		client: &http.Client{
			Timeout: cfg.OpenClawTimeout,
		},
	}
}

func (c *OpenClawClient) Forward(ctx context.Context, payload []byte) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.hookURL, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create upstream request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.hookToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "clawhook/1.0")

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("call upstream: %w", err)
	}
	defer resp.Body.Close()

	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return UpstreamStatusError{
			StatusCode: resp.StatusCode,
			RetryAfter: resp.Header.Get("Retry-After"),
		}
	}

	return nil
}

type UpstreamStatusError struct {
	StatusCode int
	RetryAfter string
}

func (e UpstreamStatusError) Error() string {
	return fmt.Sprintf("upstream returned status %d", e.StatusCode)
}
