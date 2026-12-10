package monitoring

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	defaultInterval          = time.Hour
	minInterval              = time.Minute
	defaultIntegrityInterval = 24 * time.Hour
	minIntegrityInterval     = time.Hour

	defaultDiskFreeBytes = 3 * 1024 * 1024 * 1024
	defaultMemAvailable  = 200 * 1024 * 1024

	defaultHTTPTimeout  = 5 * time.Second
	defaultSiteAttempts = 3
	defaultAppAttempts  = 2
)

// Config is intentionally small: the monitor reuses the existing Telegram
// recipients and only needs a token plus the already validated public URL.
type Config struct {
	BotToken          string
	Recipients        []int64
	DBPath            string
	StatePath         string
	SiteURL           string
	AppHealthURL      string
	Interval          time.Duration
	IntegrityInterval time.Duration
	DiskFreeBytes     uint64
	DiskRecoverBytes  uint64
	MemAvailableBytes uint64
	MemRecoverBytes   uint64
	HTTPTimeout       time.Duration
	SiteAttempts      int
	AppAttempts       int
}

// LoadConfig reads optional monitoring overrides from the environment. Missing
// values fall back to the thresholds agreed for the small production server.
func LoadConfig(botToken string, recipients []int64, publicBaseURL, dbPath string) (Config, error) {
	botToken = strings.TrimSpace(botToken)
	publicBaseURL = strings.TrimSpace(publicBaseURL)
	dbPath = strings.TrimSpace(dbPath)

	if botToken == "" {
		return Config{}, errors.New("TELEGRAM_BOT_TOKEN is not set")
	}
	if len(recipients) == 0 {
		return Config{}, errors.New("TELEGRAM_ALLOWED_USER_IDS is empty")
	}
	if publicBaseURL == "" {
		return Config{}, errors.New("PUBLIC_BASE_URL is not set")
	}
	if dbPath == "" {
		return Config{}, errors.New("database path is empty")
	}

	statePath := strings.TrimSpace(os.Getenv("TELEGRAM_MONITOR_STATE_PATH"))
	if statePath == "" {
		statePath = filepath.Join(filepath.Dir(dbPath), "monitor-state.json")
	}

	siteURL := strings.TrimSpace(os.Getenv("TELEGRAM_MONITOR_SITE_URL"))
	if siteURL == "" {
		siteURL = strings.TrimRight(publicBaseURL, "/") + "/api/settings"
	}

	appHealthURL := strings.TrimSpace(os.Getenv("TELEGRAM_MONITOR_APP_URL"))
	if appHealthURL == "" {
		appHealthURL = "http://127.0.0.1:3000/health"
	}

	interval := envDuration("TELEGRAM_MONITOR_INTERVAL", defaultInterval, minInterval)
	integrityInterval := envDuration(
		"TELEGRAM_MONITOR_INTEGRITY_INTERVAL",
		defaultIntegrityInterval,
		minIntegrityInterval,
	)

	diskFree := envMegabytes("TELEGRAM_MONITOR_DISK_FREE_MB", defaultDiskFreeBytes>>20) << 20
	diskRecover := diskFree + 1024*1024*1024

	memAvailable := envMegabytes("TELEGRAM_MONITOR_MEM_AVAILABLE_MB", defaultMemAvailable>>20) << 20
	memRecover := memAvailable + 150*1024*1024

	config := Config{
		BotToken:          botToken,
		Recipients:        append([]int64(nil), recipients...),
		DBPath:            dbPath,
		StatePath:         statePath,
		SiteURL:           siteURL,
		AppHealthURL:      appHealthURL,
		Interval:          interval,
		IntegrityInterval: integrityInterval,
		DiskFreeBytes:     diskFree,
		DiskRecoverBytes:  diskRecover,
		MemAvailableBytes: memAvailable,
		MemRecoverBytes:   memRecover,
		HTTPTimeout:       defaultHTTPTimeout,
		SiteAttempts:      defaultSiteAttempts,
		AppAttempts:       defaultAppAttempts,
	}
	if err := validateConfig(config); err != nil {
		return Config{}, err
	}
	return config, nil
}

func envDuration(name string, fallback, minimum time.Duration) time.Duration {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}

	value, err := time.ParseDuration(raw)
	if err != nil || value < minimum {
		log.Printf("WARNING: invalid %s=%q, using %s", name, raw, fallback)
		return fallback
	}
	return value
}

func envMegabytes(name string, fallback uint64) uint64 {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}

	value, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || value == 0 {
		log.Printf("WARNING: invalid %s=%q, using %d MB", name, raw, fallback)
		return fallback
	}
	return value
}

func validateConfig(cfg Config) error {
	if cfg.BotToken == "" {
		return errors.New("bot token is empty")
	}
	if len(cfg.Recipients) == 0 {
		return errors.New("recipients are empty")
	}
	if cfg.Interval < minInterval {
		return fmt.Errorf("interval %s is below %s", cfg.Interval, minInterval)
	}
	if cfg.IntegrityInterval < minIntegrityInterval {
		return fmt.Errorf("integrity interval %s is below %s", cfg.IntegrityInterval, minIntegrityInterval)
	}
	if cfg.StatePath == "" || cfg.DBPath == "" {
		return errors.New("state or database path is empty")
	}
	if cfg.DiskRecoverBytes <= cfg.DiskFreeBytes {
		return errors.New("disk recovery threshold must be above the warning threshold")
	}
	if cfg.MemRecoverBytes <= cfg.MemAvailableBytes {
		return errors.New("memory recovery threshold must be above the warning threshold")
	}
	return nil
}
