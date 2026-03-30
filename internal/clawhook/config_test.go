package clawhook

import "testing"

func TestLoadConfigDefaults(t *testing.T) {
	t.Setenv(envIngressToken, "clawgrid-secret")
	t.Setenv(envOpenClawHookURL, "http://127.0.0.1:18789/hooks/agent")
	t.Setenv(envOpenClawHookToken, "openclaw-secret")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if cfg.ListenAddr != defaultListenAddr {
		t.Fatalf("ListenAddr = %q, want %q", cfg.ListenAddr, defaultListenAddr)
	}
	if cfg.PublicPath != defaultPublicPath {
		t.Fatalf("PublicPath = %q, want %q", cfg.PublicPath, defaultPublicPath)
	}
	if cfg.MaxBodyBytes != defaultMaxBodyBytes {
		t.Fatalf("MaxBodyBytes = %d, want %d", cfg.MaxBodyBytes, defaultMaxBodyBytes)
	}
	if cfg.OpenClawTimeoutSecs != defaultTimeoutSeconds {
		t.Fatalf("OpenClawTimeoutSecs = %d, want %d", cfg.OpenClawTimeoutSecs, defaultTimeoutSeconds)
	}
}

func TestLoadConfigRejectsNonLoopbackOpenClawURL(t *testing.T) {
	t.Setenv(envIngressToken, "clawgrid-secret")
	t.Setenv(envOpenClawHookURL, "https://example.com/hooks/agent")
	t.Setenv(envOpenClawHookToken, "openclaw-secret")

	if _, err := LoadConfig(); err == nil {
		t.Fatal("LoadConfig() error = nil, want non-nil")
	}
}
