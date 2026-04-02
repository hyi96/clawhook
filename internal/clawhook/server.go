package clawhook

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
)

type Server struct {
	logger            *slog.Logger
	publicPath        string
	ingressToken      string
	maxBodyBytes      int64
	forwardMode       ForwardMode
	forwardOverrides  ForwardOverrides
	openClawForwarder Forwarder
}

func NewServer(cfg Config, logger *slog.Logger) *Server {
	return NewServerWithForwarder(cfg.PublicPath, cfg.IngressToken, cfg.MaxBodyBytes, cfg.OpenClawForwardMode, cfg.OpenClawOverrides, NewOpenClawClient(cfg), logger)
}

func NewServerWithForwarder(publicPath string, ingressToken string, maxBodyBytes int64, forwardMode ForwardMode, forwardOverrides ForwardOverrides, openClawForwarder Forwarder, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}

	return &Server{
		logger:            logger,
		publicPath:        publicPath,
		ingressToken:      ingressToken,
		maxBodyBytes:      maxBodyBytes,
		forwardMode:       forwardMode,
		forwardOverrides:  forwardOverrides,
		openClawForwarder: openClawForwarder,
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST "+s.publicPath, s.handleHook)
	return mux
}

func (s *Server) handleHook(w http.ResponseWriter, r *http.Request) {
	requestID := sanitizeRequestID(r.Header.Get("X-Request-ID"))
	if requestID == "" {
		requestID = randomRequestID()
	}
	w.Header().Set("X-Request-ID", requestID)

	name := ""

	if r.URL.Query().Has("token") {
		s.logOutcome(r.Context(), requestID, name, "bad_request", slog.LevelWarn)
		writeJSON(w, http.StatusBadRequest, responseEnvelope{
			Error:     "bad_request",
			RequestID: requestID,
		})
		return
	}

	if !requestHasValidToken(r, s.ingressToken) {
		s.logOutcome(r.Context(), requestID, name, "unauthorized", slog.LevelWarn)
		writeJSON(w, http.StatusUnauthorized, responseEnvelope{
			Error:     "unauthorized",
			RequestID: requestID,
		})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, s.maxBodyBytes)
	defer r.Body.Close()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			s.logOutcome(r.Context(), requestID, name, "payload_too_large", slog.LevelWarn)
			writeJSON(w, http.StatusRequestEntityTooLarge, responseEnvelope{
				Error:     "payload_too_large",
				RequestID: requestID,
			})
			return
		}

		s.logOutcome(r.Context(), requestID, name, "bad_request", slog.LevelWarn)
		writeJSON(w, http.StatusBadRequest, responseEnvelope{
			Error:     "bad_request",
			RequestID: requestID,
		})
		return
	}

	payload, err := ValidateIncomingHook(body)
	if err != nil {
		name = payload.Name
		s.logOutcome(r.Context(), requestID, name, "bad_request", slog.LevelWarn)
		writeJSON(w, http.StatusBadRequest, responseEnvelope{
			Error:     "bad_request",
			RequestID: requestID,
		})
		return
	}

	name = payload.EffectiveName(s.forwardOverrides)
	forwardBody := payload.ForwardBody(s.forwardMode, body, s.forwardOverrides)

	if err := s.openClawForwarder.Forward(r.Context(), forwardBody); err != nil {
		attrs := []any{"request_id", requestID, "name", name, "outcome", "upstream_rejected"}
		var upstreamStatusErr UpstreamStatusError
		statusCode := http.StatusBadGateway
		errorCode := "upstream_unavailable"
		if errors.As(err, &upstreamStatusErr) {
			attrs = append(attrs, "upstream_status", upstreamStatusErr.StatusCode)
			switch upstreamStatusErr.StatusCode {
			case http.StatusBadRequest:
				statusCode = http.StatusBadRequest
				errorCode = "bad_request"
			case http.StatusRequestEntityTooLarge:
				statusCode = http.StatusRequestEntityTooLarge
				errorCode = "payload_too_large"
			case http.StatusTooManyRequests:
				statusCode = http.StatusTooManyRequests
				errorCode = "rate_limited"
				if upstreamStatusErr.RetryAfter != "" {
					w.Header().Set("Retry-After", upstreamStatusErr.RetryAfter)
				}
			}
		}
		s.logger.LogAttrs(r.Context(), slog.LevelWarn, "hook request rejected", toAttrs(attrs)...)
		writeJSON(w, statusCode, responseEnvelope{
			Error:     errorCode,
			RequestID: requestID,
		})
		return
	}

	s.logOutcome(r.Context(), requestID, name, "accepted", slog.LevelInfo)
	writeJSON(w, http.StatusOK, responseEnvelope{
		Status:    "accepted",
		RequestID: requestID,
	})
}

type responseEnvelope struct {
	Status    string `json:"status,omitempty"`
	Error     string `json:"error,omitempty"`
	RequestID string `json:"request_id"`
}

func writeJSON(w http.ResponseWriter, status int, payload responseEnvelope) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(payload)
}

func (s *Server) logOutcome(ctx context.Context, requestID string, name string, outcome string, level slog.Level) {
	s.logger.LogAttrs(ctx, level, "hook request handled",
		slog.String("request_id", requestID),
		slog.String("name", name),
		slog.String("outcome", outcome),
	)
}

func requestHasValidToken(r *http.Request, expectedToken string) bool {
	if constantTimeBearerMatch(r.Header.Get("Authorization"), expectedToken) {
		return true
	}
	return constantTimeCompare(strings.TrimSpace(r.Header.Get("X-Openclaw-Token")), expectedToken)
}

func constantTimeBearerMatch(authHeader string, expectedToken string) bool {
	parts := strings.Fields(authHeader)
	if len(parts) != 2 {
		return false
	}
	if !strings.EqualFold(parts[0], "Bearer") {
		return false
	}
	return constantTimeCompare(parts[1], expectedToken)
}

func constantTimeCompare(left string, right string) bool {
	if left == "" || right == "" {
		return false
	}

	leftHash := sha256.Sum256([]byte(left))
	rightHash := sha256.Sum256([]byte(right))

	return subtle.ConstantTimeCompare(leftHash[:], rightHash[:]) == 1
}

func sanitizeRequestID(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || len(value) > 128 {
		return ""
	}

	for _, r := range value {
		if r < 33 || r > 126 {
			return ""
		}
	}

	return value
}

func randomRequestID() string {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "clawhook-fallback"
	}
	return hex.EncodeToString(buf)
}

func toAttrs(values []any) []slog.Attr {
	attrs := make([]slog.Attr, 0, len(values)/2)
	for i := 0; i+1 < len(values); i += 2 {
		key, ok := values[i].(string)
		if !ok {
			continue
		}
		attrs = append(attrs, slog.Any(key, values[i+1]))
	}
	return attrs
}
