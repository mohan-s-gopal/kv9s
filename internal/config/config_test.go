package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFallsBackToLegacyConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // Windows

	legacyDir := filepath.Join(home, ".redis-valkey-tui")
	if err := os.MkdirAll(legacyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	legacy := `{"redis":{"host":"legacy-host","port":6400}}`
	if err := os.WriteFile(filepath.Join(legacyDir, "config.json"), []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Redis.Host != "legacy-host" || cfg.Redis.Port != 6400 {
		t.Errorf("legacy config not used: %+v", cfg.Redis)
	}

	// A new-location file wins once it exists.
	newDir := filepath.Join(home, ".kv9s")
	if err := os.MkdirAll(newDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(newDir, "config.json"), []byte(`{"redis":{"host":"new-host"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Redis.Host != "new-host" {
		t.Errorf("new config should win, got host %q", cfg.Redis.Host)
	}
}

func TestLoadDefaultsWhenNoConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Redis.Host != "localhost" || cfg.Redis.Port != 6379 || cfg.ReadOnly {
		t.Errorf("unexpected defaults: %+v", cfg)
	}
}
