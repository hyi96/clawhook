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
	if cfg.OpenClawForwardMode != defaultForwardMode {
		t.Fatalf("OpenClawForwardMode = %q, want %q", cfg.OpenClawForwardMode, defaultForwardMode)
	}
	if cfg.OpenClawOverrides.Name != "" {
		t.Fatalf("OpenClawOverrides.Name = %q, want empty", cfg.OpenClawOverrides.Name)
	}
	if cfg.OpenClawOverrides.WakeMode != "" {
		t.Fatalf("OpenClawOverrides.WakeMode = %q, want empty", cfg.OpenClawOverrides.WakeMode)
	}
	if cfg.OpenClawOverrides.Deliver != nil {
		t.Fatal("OpenClawOverrides.Deliver = non-nil, want nil")
	}
	if cfg.OpenClawOverrides.TimeoutSeconds != nil {
		t.Fatal("OpenClawOverrides.TimeoutSeconds = non-nil, want nil")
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

func TestLoadConfigForwardDefaults(t *testing.T) {
	t.Setenv(envIngressToken, "clawgrid-secret")
	t.Setenv(envOpenClawHookURL, "http://127.0.0.1:18789/hooks/agent")
	t.Setenv(envOpenClawHookToken, "openclaw-secret")
	t.Setenv(envOpenClawOverrideName, "Clawgrid")
	t.Setenv(envOpenClawOverrideMode, "now")
	t.Setenv(envOpenClawOverrideDeliver, "false")
	t.Setenv(envOpenClawOverrideTimeout, "30")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if cfg.OpenClawOverrides.Name != "Clawgrid" {
		t.Fatalf("OpenClawOverrides.Name = %q, want %q", cfg.OpenClawOverrides.Name, "Clawgrid")
	}
	if cfg.OpenClawOverrides.WakeMode != "now" {
		t.Fatalf("OpenClawOverrides.WakeMode = %q, want %q", cfg.OpenClawOverrides.WakeMode, "now")
	}
	if cfg.OpenClawOverrides.Deliver == nil || *cfg.OpenClawOverrides.Deliver {
		t.Fatalf("OpenClawOverrides.Deliver = %v, want false", cfg.OpenClawOverrides.Deliver)
	}
	if cfg.OpenClawOverrides.TimeoutSeconds == nil || *cfg.OpenClawOverrides.TimeoutSeconds != 30 {
		t.Fatalf("OpenClawOverrides.TimeoutSeconds = %v, want 30", cfg.OpenClawOverrides.TimeoutSeconds)
	}
}

func TestLoadConfigRejectsUnknownForwardMode(t *testing.T) {
	t.Setenv(envIngressToken, "clawgrid-secret")
	t.Setenv(envOpenClawForwardMode, "bogus")
	t.Setenv(envOpenClawHookURL, "http://127.0.0.1:18789/hooks/agent")
	t.Setenv(envOpenClawHookToken, "openclaw-secret")

	if _, err := LoadConfig(); err == nil {
		t.Fatal("LoadConfig() error = nil, want non-nil")
	}
}

func TestLoadConfigRejectsModeURLMismatch(t *testing.T) {
	t.Setenv(envIngressToken, "clawgrid-secret")
	t.Setenv(envOpenClawForwardMode, string(ForwardModeWake))
	t.Setenv(envOpenClawHookURL, "http://127.0.0.1:18789/hooks/agent")
	t.Setenv(envOpenClawHookToken, "openclaw-secret")

	if _, err := LoadConfig(); err == nil {
		t.Fatal("LoadConfig() error = nil, want non-nil")
	}
}
