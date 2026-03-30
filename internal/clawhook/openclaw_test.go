package clawhook

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestOpenClawClientForward(t *testing.T) {
	t.Parallel()

	var authHeader string
	var contentType string
	var payload string

	client := &OpenClawClient{
		hookURL:   "http://127.0.0.1:18789/hooks/agent",
		hookToken: "openclaw-secret",
		client: &http.Client{
			Timeout: 2 * time.Second,
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				authHeader = r.Header.Get("Authorization")
				contentType = r.Header.Get("Content-Type")

				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Fatalf("ReadAll() error = %v", err)
				}
				payload = string(body)

				return &http.Response{
					StatusCode: http.StatusAccepted,
					Body:       io.NopCloser(strings.NewReader("")),
					Header:     make(http.Header),
				}, nil
			}),
		},
	}

	err := client.Forward(context.Background(), []byte(`{"message":"wake up","name":"Email"}`))
	if err != nil {
		t.Fatalf("Forward() error = %v", err)
	}

	if authHeader != "Bearer openclaw-secret" {
		t.Fatalf("Authorization = %q, want %q", authHeader, "Bearer openclaw-secret")
	}
	if contentType != "application/json" {
		t.Fatalf("Content-Type = %q, want %q", contentType, "application/json")
	}
	if payload != `{"message":"wake up","name":"Email"}` {
		t.Fatalf("payload = %q, want %q", payload, `{"message":"wake up","name":"Email"}`)
	}
}

func TestOpenClawClientForwardReturnsStatusError(t *testing.T) {
	t.Parallel()

	client := &OpenClawClient{
		hookURL:   "http://127.0.0.1:18789/hooks/agent",
		hookToken: "openclaw-secret",
		client: &http.Client{
			Timeout: 2 * time.Second,
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusBadRequest,
					Body:       io.NopCloser(strings.NewReader("")),
					Header:     make(http.Header),
				}, nil
			}),
		},
	}

	err := client.Forward(context.Background(), []byte(`{"message":"wake up"}`))
	if err == nil {
		t.Fatal("Forward() error = nil, want non-nil")
	}

	var statusErr UpstreamStatusError
	if ok := errors.As(err, &statusErr); !ok {
		t.Fatalf("Forward() error = %T, want UpstreamStatusError", err)
	}
	if statusErr.StatusCode != http.StatusBadRequest {
		t.Fatalf("StatusCode = %d, want %d", statusErr.StatusCode, http.StatusBadRequest)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}
