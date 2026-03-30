package clawhook

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServerRejectsUnauthorizedRequests(t *testing.T) {
	t.Parallel()

	forwarder := &stubForwarder{}
	server := NewServerWithForwarder("/hooks/agent", "ingress-secret", 64*1024, forwarder, discardLogger()).Handler()

	req := httptest.NewRequest(http.MethodPost, "/hooks/agent", strings.NewReader(validBody))
	res := httptest.NewRecorder()

	server.ServeHTTP(res, req)

	if res.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusUnauthorized)
	}
	if forwarder.called {
		t.Fatal("forwarder should not have been called")
	}
}

func TestServerAcceptsXOpenClawToken(t *testing.T) {
	t.Parallel()

	forwarder := &stubForwarder{}
	server := NewServerWithForwarder("/hooks/agent", "ingress-secret", 64*1024, forwarder, discardLogger()).Handler()

	req := httptest.NewRequest(http.MethodPost, "/hooks/agent", strings.NewReader(validBody))
	req.Header.Set("X-Openclaw-Token", "ingress-secret")
	res := httptest.NewRecorder()

	server.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusOK)
	}
	if !forwarder.called {
		t.Fatal("forwarder should have been called")
	}
}

func TestServerRejectsQueryStringTokens(t *testing.T) {
	t.Parallel()

	server := NewServerWithForwarder("/hooks/agent", "ingress-secret", 64*1024, &stubForwarder{}, discardLogger()).Handler()

	req := httptest.NewRequest(http.MethodPost, "/hooks/agent?token=ingress-secret", strings.NewReader(validBody))
	req.Header.Set("Authorization", "Bearer ingress-secret")
	res := httptest.NewRecorder()

	server.ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusBadRequest)
	}
}

func TestServerRejectsMalformedJSON(t *testing.T) {
	t.Parallel()

	server := NewServerWithForwarder("/hooks/agent", "ingress-secret", 64*1024, &stubForwarder{}, discardLogger()).Handler()

	req := httptest.NewRequest(http.MethodPost, "/hooks/agent", strings.NewReader("{"))
	req.Header.Set("Authorization", "Bearer ingress-secret")
	res := httptest.NewRecorder()

	server.ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusBadRequest)
	}
}

func TestServerRejectsMissingFields(t *testing.T) {
	t.Parallel()

	server := NewServerWithForwarder("/hooks/agent", "ingress-secret", 64*1024, &stubForwarder{}, discardLogger()).Handler()

	req := httptest.NewRequest(http.MethodPost, "/hooks/agent", strings.NewReader(`{"name":"ops","wakeMode":"now"}`))
	req.Header.Set("Authorization", "Bearer ingress-secret")
	res := httptest.NewRecorder()

	server.ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusBadRequest)
	}
}

func TestServerRejectsNonStringMessage(t *testing.T) {
	t.Parallel()

	server := NewServerWithForwarder("/hooks/agent", "ingress-secret", 64*1024, &stubForwarder{}, discardLogger()).Handler()

	req := httptest.NewRequest(http.MethodPost, "/hooks/agent", strings.NewReader(`{"message":123}`))
	req.Header.Set("Authorization", "Bearer ingress-secret")
	res := httptest.NewRecorder()

	server.ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusBadRequest)
	}
}

func TestServerRejectsOversizedBodies(t *testing.T) {
	t.Parallel()

	server := NewServerWithForwarder("/hooks/agent", "ingress-secret", 10, &stubForwarder{}, discardLogger()).Handler()

	req := httptest.NewRequest(http.MethodPost, "/hooks/agent", strings.NewReader(validBody))
	req.Header.Set("Authorization", "Bearer ingress-secret")
	res := httptest.NewRecorder()

	server.ServeHTTP(res, req)

	if res.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusRequestEntityTooLarge)
	}
}

func TestServerForwardsValidRequests(t *testing.T) {
	t.Parallel()

	forwarder := &stubForwarder{}
	server := NewServerWithForwarder("/hooks/agent", "ingress-secret", 64*1024, forwarder, discardLogger()).Handler()

	req := httptest.NewRequest(http.MethodPost, "/hooks/agent", strings.NewReader(validBody))
	req.Header.Set("Authorization", "Bearer ingress-secret")
	req.Header.Set("X-Request-ID", "req_123")
	res := httptest.NewRecorder()

	server.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusOK)
	}
	if got := res.Header().Get("X-Request-ID"); got != "req_123" {
		t.Fatalf("X-Request-ID = %q, want %q", got, "req_123")
	}
	if !forwarder.called {
		t.Fatal("forwarder should have been called")
	}
	if strings.TrimSpace(string(forwarder.payload)) != strings.TrimSpace(validBody) {
		t.Fatalf("payload = %q, want %q", string(forwarder.payload), validBody)
	}

	var payload responseEnvelope
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if payload.Status != "accepted" {
		t.Fatalf("Status = %q, want %q", payload.Status, "accepted")
	}
}

func TestServerMapsUpstreamValidationFailures(t *testing.T) {
	t.Parallel()

	server := NewServerWithForwarder("/hooks/agent", "ingress-secret", 64*1024, &stubForwarder{
		err: UpstreamStatusError{StatusCode: http.StatusBadRequest},
	}, discardLogger()).Handler()

	req := httptest.NewRequest(http.MethodPost, "/hooks/agent", strings.NewReader(validBody))
	req.Header.Set("Authorization", "Bearer ingress-secret")
	res := httptest.NewRecorder()

	server.ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusBadRequest)
	}
}

func TestServerMapsUpstreamRateLimits(t *testing.T) {
	t.Parallel()

	server := NewServerWithForwarder("/hooks/agent", "ingress-secret", 64*1024, &stubForwarder{
		err: UpstreamStatusError{StatusCode: http.StatusTooManyRequests, RetryAfter: "30"},
	}, discardLogger()).Handler()

	req := httptest.NewRequest(http.MethodPost, "/hooks/agent", strings.NewReader(validBody))
	req.Header.Set("Authorization", "Bearer ingress-secret")
	res := httptest.NewRecorder()

	server.ServeHTTP(res, req)

	if res.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want %d", res.Code, http.StatusTooManyRequests)
	}
	if got := res.Header().Get("Retry-After"); got != "30" {
		t.Fatalf("Retry-After = %q, want %q", got, "30")
	}
}

const validBody = `{
  "message": "wake the local agent",
  "name": "ops",
  "agentId": "hooks",
  "sessionKey": "hook:external",
  "wakeMode": "next-heartbeat",
  "deliver": true,
  "channel": "last",
  "to": "+15551234567",
  "model": "openai/gpt-5.2-mini",
  "thinking": "low",
  "timeoutSeconds": 90
}`

type stubForwarder struct {
	called  bool
	payload []byte
	err     error
}

func (s *stubForwarder) Forward(_ context.Context, payload []byte) error {
	s.called = true
	s.payload = append([]byte(nil), payload...)
	return s.err
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}
