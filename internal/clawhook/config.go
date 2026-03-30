package clawhook

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"path"
	"strconv"
	"strings"
	"time"
)

const (
	defaultListenAddr      = "127.0.0.1:4187"
	defaultPublicPath      = "/hooks/agent"
	defaultTimeoutSeconds  = 60
	defaultMaxBodyBytes    = 64 * 1024
	envListenAddr          = "CLAWHOOK_LISTEN_ADDR"
	envIngressToken        = "CLAWHOOK_INGRESS_TOKEN"
	envMaxBodyBytes        = "CLAWHOOK_MAX_BODY_BYTES"
	envPublicPath          = "CLAWHOOK_PUBLIC_PATH"
	envOpenClawHookURL     = "OPENCLAW_HOOK_URL"
	envOpenClawHookToken   = "OPENCLAW_HOOK_TOKEN"
	envOpenClawTimeoutSecs = "OPENCLAW_TIMEOUT_SECONDS"
)

type Config struct {
	ListenAddr          string
	PublicPath          string
	IngressToken        string
	MaxBodyBytes        int64
	OpenClawHookURL     string
	OpenClawHookToken   string
	OpenClawTimeout     time.Duration
	OpenClawTimeoutSecs int
}

func LoadConfig() (Config, error) {
	listenAddr := valueOrDefault(os.Getenv(envListenAddr), defaultListenAddr)
	if _, err := net.ResolveTCPAddr("tcp", listenAddr); err != nil {
		return Config{}, fmt.Errorf("%s must be a valid TCP address: %w", envListenAddr, err)
	}

	publicPath, err := normalizePublicPath(valueOrDefault(os.Getenv(envPublicPath), defaultPublicPath))
	if err != nil {
		return Config{}, fmt.Errorf("%s is invalid: %w", envPublicPath, err)
	}

	ingressToken := os.Getenv(envIngressToken)
	if strings.TrimSpace(ingressToken) == "" {
		return Config{}, fmt.Errorf("%s is required", envIngressToken)
	}

	maxBodyBytes, err := parsePositiveInt64(envMaxBodyBytes, valueOrDefault(os.Getenv(envMaxBodyBytes), strconv.FormatInt(defaultMaxBodyBytes, 10)))
	if err != nil {
		return Config{}, err
	}

	openClawHookURL := os.Getenv(envOpenClawHookURL)
	if strings.TrimSpace(openClawHookURL) == "" {
		return Config{}, fmt.Errorf("%s is required", envOpenClawHookURL)
	}
	if err := validateLoopbackHookURL(openClawHookURL); err != nil {
		return Config{}, fmt.Errorf("%s is invalid: %w", envOpenClawHookURL, err)
	}

	openClawHookToken := os.Getenv(envOpenClawHookToken)
	if strings.TrimSpace(openClawHookToken) == "" {
		return Config{}, fmt.Errorf("%s is required", envOpenClawHookToken)
	}

	timeoutSeconds, err := parsePositiveInt(envOpenClawTimeoutSecs, valueOrDefault(os.Getenv(envOpenClawTimeoutSecs), strconv.Itoa(defaultTimeoutSeconds)))
	if err != nil {
		return Config{}, err
	}

	return Config{
		ListenAddr:          listenAddr,
		PublicPath:          publicPath,
		IngressToken:        ingressToken,
		MaxBodyBytes:        maxBodyBytes,
		OpenClawHookURL:     openClawHookURL,
		OpenClawHookToken:   openClawHookToken,
		OpenClawTimeout:     time.Duration(timeoutSeconds) * time.Second,
		OpenClawTimeoutSecs: timeoutSeconds,
	}, nil
}

func valueOrDefault(value string, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func parsePositiveInt(name string, raw string) (int, error) {
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be a positive integer: %w", name, err)
	}
	if value <= 0 {
		return 0, fmt.Errorf("%s must be greater than zero", name)
	}
	return value, nil
}

func parsePositiveInt64(name string, raw string) (int64, error) {
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be a positive integer: %w", name, err)
	}
	if value <= 0 {
		return 0, fmt.Errorf("%s must be greater than zero", name)
	}
	return value, nil
}

func normalizePublicPath(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("path cannot be empty")
	}

	if !strings.HasPrefix(raw, "/") {
		raw = "/" + raw
	}

	cleaned := path.Clean(raw)
	if cleaned == "." || !strings.HasPrefix(cleaned, "/") {
		return "", fmt.Errorf("path must start with /")
	}
	if strings.ContainsAny(cleaned, " \t\r\n") {
		return "", fmt.Errorf("path cannot contain whitespace")
	}

	return cleaned, nil
}

func validateLoopbackHookURL(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("parse URL: %w", err)
	}

	if !parsed.IsAbs() {
		return fmt.Errorf("must be an absolute URL")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("scheme must be http or https")
	}
	if parsed.Hostname() == "" {
		return fmt.Errorf("host is required")
	}
	if parsed.User != nil {
		return fmt.Errorf("userinfo is not allowed")
	}
	if parsed.Path == "" {
		return fmt.Errorf("path is required")
	}

	ip := net.ParseIP(parsed.Hostname())
	if ip == nil {
		return fmt.Errorf("host must be an IP loopback address")
	}
	if !ip.IsLoopback() {
		return fmt.Errorf("host must be loopback-only")
	}

	return nil
}
