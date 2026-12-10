package monitoring

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStateRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "monitor-state.json")
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

	state := newState()
	state.Panels["101"] = &Panel{
		ChatID:    101,
		MessageID: 777,
		Pinned:    true,
		UpdatedAt: now,
	}
	state.Problems["disk"] = Problem{Since: now, LastDetail: "low"}
	state.IntegrityCheckAt = now
	state.IntegrityNextAt = now.Add(24 * time.Hour)
	state.IntegrityOK = true

	if err := saveState(path, state); err != nil {
		t.Fatalf("save: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %o, want 600", info.Mode().Perm())
	}

	loaded, err := loadState(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	panel := loaded.Panels["101"]
	if panel == nil || panel.MessageID != 777 || !panel.Pinned {
		t.Fatalf("panel = %+v", panel)
	}
	if !loaded.IntegrityOK || !loaded.IntegrityCheckAt.Equal(now) {
		t.Fatalf("integrity state lost: %+v", loaded)
	}
	if loaded.Problems["disk"].LastDetail != "low" {
		t.Fatalf("problem state lost: %+v", loaded.Problems)
	}
}

func TestStateMissingFileStartsEmpty(t *testing.T) {
	state, err := loadState(filepath.Join(t.TempDir(), "missing.json"))
	if err != nil {
		t.Fatalf("load missing state: %v", err)
	}
	if state.Panels == nil || state.Problems == nil {
		t.Fatalf("maps not initialized: %+v", state)
	}
	if len(state.Panels) != 0 || len(state.Problems) != 0 {
		t.Fatalf("unexpected state: %+v", state)
	}
}

func TestLoadConfigDefaultsAndOverrides(t *testing.T) {
	for _, name := range []string{
		"TELEGRAM_MONITOR_STATE_PATH",
		"TELEGRAM_MONITOR_SITE_URL",
		"TELEGRAM_MONITOR_APP_URL",
		"TELEGRAM_MONITOR_INTERVAL",
		"TELEGRAM_MONITOR_INTEGRITY_INTERVAL",
		"TELEGRAM_MONITOR_DISK_FREE_MB",
		"TELEGRAM_MONITOR_MEM_AVAILABLE_MB",
	} {
		t.Setenv(name, "")
	}

	cfg, err := LoadConfig(
		"token",
		[]int64{101, 202},
		"https://example.test/",
		filepath.Join(t.TempDir(), "orders.db"),
	)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if cfg.SiteURL != "https://example.test/api/settings" {
		t.Fatalf("site url = %q", cfg.SiteURL)
	}
	if cfg.AppHealthURL != "http://127.0.0.1:3000/health" {
		t.Fatalf("app url = %q", cfg.AppHealthURL)
	}
	if cfg.Interval != time.Hour {
		t.Fatalf("interval = %s", cfg.Interval)
	}
	if cfg.IntegrityInterval != 24*time.Hour {
		t.Fatalf("integrity interval = %s", cfg.IntegrityInterval)
	}
	if cfg.DiskFreeBytes != 3*1024*1024*1024 {
		t.Fatalf("disk threshold = %d", cfg.DiskFreeBytes)
	}
	if cfg.MemAvailableBytes != 200*1024*1024 {
		t.Fatalf("memory threshold = %d", cfg.MemAvailableBytes)
	}

	t.Setenv("TELEGRAM_MONITOR_INTERVAL", "2h")
	t.Setenv("TELEGRAM_MONITOR_DISK_FREE_MB", "4096")
	t.Setenv("TELEGRAM_MONITOR_MEM_AVAILABLE_MB", "256")
	cfg, err = LoadConfig(
		"token",
		[]int64{101},
		"https://example.test",
		filepath.Join(t.TempDir(), "orders.db"),
	)
	if err != nil {
		t.Fatalf("load overridden config: %v", err)
	}
	if cfg.Interval != 2*time.Hour {
		t.Fatalf("interval = %s", cfg.Interval)
	}
	if cfg.DiskFreeBytes != 4*1024*1024*1024 {
		t.Fatalf("disk threshold = %d", cfg.DiskFreeBytes)
	}
	if cfg.MemAvailableBytes != 256*1024*1024 {
		t.Fatalf("memory threshold = %d", cfg.MemAvailableBytes)
	}
}

func TestLoadConfigRejectsIncompleteTelegram(t *testing.T) {
	if _, err := LoadConfig("", []int64{101}, "https://example.test", "/tmp/orders.db"); err == nil {
		t.Fatalf("empty token must fail")
	}
	if _, err := LoadConfig("token", nil, "https://example.test", "/tmp/orders.db"); err == nil {
		t.Fatalf("empty recipients must fail")
	}
	if _, err := LoadConfig("token", []int64{101}, "", "/tmp/orders.db"); err == nil {
		t.Fatalf("empty public url must fail")
	}
}
