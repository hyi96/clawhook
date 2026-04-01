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
	if cfg.OpenClawDefaults.Name != "" {
		t.Fatalf("OpenClawDefaults.Name = %q, want empty", cfg.OpenClawDefaults.Name)
	}
	if cfg.OpenClawDefaults.WakeMode != "" {
		t.Fatalf("OpenClawDefaults.WakeMode = %q, want empty", cfg.OpenClawDefaults.WakeMode)
	}
	if cfg.OpenClawDefaults.Deliver != nil {
		t.Fatal("OpenClawDefaults.Deliver = non-nil, want nil")
	}
	if cfg.OpenClawDefaults.TimeoutSeconds != nil {
		t.Fatal("OpenClawDefaults.TimeoutSeconds = non-nil, want nil")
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
	t.Setenv(envOpenClawDefaultName, "Clawgrid")
	t.Setenv(envOpenClawDefaultMode, "now")
	t.Setenv(envOpenClawDefaultDeliver, "false")
	t.Setenv(envOpenClawDefaultTimeout, "30")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if cfg.OpenClawDefaults.Name != "Clawgrid" {
		t.Fatalf("OpenClawDefaults.Name = %q, want %q", cfg.OpenClawDefaults.Name, "Clawgrid")
	}
	if cfg.OpenClawDefaults.WakeMode != "now" {
		t.Fatalf("OpenClawDefaults.WakeMode = %q, want %q", cfg.OpenClawDefaults.WakeMode, "now")
	}
	if cfg.OpenClawDefaults.Deliver == nil || *cfg.OpenClawDefaults.Deliver {
		t.Fatalf("OpenClawDefaults.Deliver = %v, want false", cfg.OpenClawDefaults.Deliver)
	}
	if cfg.OpenClawDefaults.TimeoutSeconds == nil || *cfg.OpenClawDefaults.TimeoutSeconds != 30 {
		t.Fatalf("OpenClawDefaults.TimeoutSeconds = %v, want 30", cfg.OpenClawDefaults.TimeoutSeconds)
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
