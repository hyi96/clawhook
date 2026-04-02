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
	defaultListenAddr          = "127.0.0.1:4187"
	defaultPublicPath          = "/hooks/agent"
	defaultForwardMode         = ForwardModeAgent
	defaultTimeoutSeconds      = 60
	defaultMaxBodyBytes        = 64 * 1024
	envListenAddr              = "CLAWHOOK_LISTEN_ADDR"
	envIngressToken            = "CLAWHOOK_INGRESS_TOKEN"
	envMaxBodyBytes            = "CLAWHOOK_MAX_BODY_BYTES"
	envPublicPath              = "CLAWHOOK_PUBLIC_PATH"
	envOpenClawForwardMode     = "OPENCLAW_FORWARD_MODE"
	envOpenClawOverrideName    = "OPENCLAW_OVERRIDE_NAME"
	envOpenClawOverrideMode    = "OPENCLAW_OVERRIDE_WAKE_MODE"
	envOpenClawOverrideDeliver = "OPENCLAW_OVERRIDE_DELIVER"
	envOpenClawOverrideTimeout = "OPENCLAW_OVERRIDE_TIMEOUT_SECONDS"
	envOpenClawHookURL         = "OPENCLAW_HOOK_URL"
	envOpenClawHookToken       = "OPENCLAW_HOOK_TOKEN"
	envOpenClawTimeoutSecs     = "OPENCLAW_TIMEOUT_SECONDS"
)

type Config struct {
	ListenAddr          string
	PublicPath          string
	IngressToken        string
	MaxBodyBytes        int64
	OpenClawForwardMode ForwardMode
	OpenClawOverrides   ForwardOverrides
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

	openClawForwardMode, err := parseForwardMode(valueOrDefault(os.Getenv(envOpenClawForwardMode), string(defaultForwardMode)))
	if err != nil {
		return Config{}, fmt.Errorf("%s is invalid: %w", envOpenClawForwardMode, err)
	}

	openClawOverrides, err := loadForwardOverrides()
	if err != nil {
		return Config{}, err
	}

	maxBodyBytes, err := parsePositiveInt64(envMaxBodyBytes, valueOrDefault(os.Getenv(envMaxBodyBytes), strconv.FormatInt(defaultMaxBodyBytes, 10)))
	if err != nil {
		return Config{}, err
	}

	openClawHookURL := os.Getenv(envOpenClawHookURL)
	if strings.TrimSpace(openClawHookURL) == "" {
		return Config{}, fmt.Errorf("%s is required", envOpenClawHookURL)
	}
	if err := validateLoopbackHookURL(openClawHookURL, openClawForwardMode); err != nil {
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
		OpenClawForwardMode: openClawForwardMode,
		OpenClawOverrides:   openClawOverrides,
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

func parseOptionalBool(name string, raw string) (*bool, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}

	value, err := strconv.ParseBool(raw)
	if err != nil {
		return nil, fmt.Errorf("%s must be true or false: %w", name, err)
	}

	return &value, nil
}

func parseOptionalPositiveInt(name string, raw string) (*int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}

	value, err := parsePositiveInt(name, raw)
	if err != nil {
		return nil, err
	}

	return &value, nil
}

func parseOptionalWakeMode(name string, raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}

	switch raw {
	case "now", "next-heartbeat":
		return raw, nil
	default:
		return "", fmt.Errorf("%s must be %q or %q", name, "now", "next-heartbeat")
	}
}

func loadForwardOverrides() (ForwardOverrides, error) {
	defaultWakeMode, err := parseOptionalWakeMode(envOpenClawOverrideMode, os.Getenv(envOpenClawOverrideMode))
	if err != nil {
		return ForwardOverrides{}, err
	}

	defaultDeliver, err := parseOptionalBool(envOpenClawOverrideDeliver, os.Getenv(envOpenClawOverrideDeliver))
	if err != nil {
		return ForwardOverrides{}, err
	}

	defaultTimeoutSeconds, err := parseOptionalPositiveInt(envOpenClawOverrideTimeout, os.Getenv(envOpenClawOverrideTimeout))
	if err != nil {
		return ForwardOverrides{}, err
	}

	return ForwardOverrides{
		Name:           strings.TrimSpace(os.Getenv(envOpenClawOverrideName)),
		WakeMode:       defaultWakeMode,
		Deliver:        defaultDeliver,
		TimeoutSeconds: defaultTimeoutSeconds,
	}, nil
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

func validateLoopbackHookURL(raw string, forwardMode ForwardMode) error {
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
	if path.Base(parsed.Path) != string(forwardMode) {
		return fmt.Errorf("path must end with /%s when %s=%q", forwardMode, envOpenClawForwardMode, forwardMode)
	}

	return nil
}
