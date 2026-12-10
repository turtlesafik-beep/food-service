package monitoring

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"food-service/internal/maintenance"
)

var errMaintenance = errors.New("maintenance in progress")

// Snapshot is one best-effort observation of the machine and the service.
// Individual fields carry their own error so a failed site check never hides
// a valid disk or memory reading.
type Snapshot struct {
	CollectedAt time.Time
	Skipped     bool

	HostUptime    time.Duration
	HostUptimeErr string
	AppUptime     time.Duration

	CPUOK      bool
	CPUPercent float64
	LoadOK     bool
	Load1      float64
	Load5      float64
	Load15     float64

	MemOK        bool
	MemErr       string
	MemTotal     uint64
	MemAvailable uint64
	SwapTotal    uint64
	SwapFree     uint64

	DiskOK    bool
	DiskErr   string
	DiskTotal uint64
	DiskFree  uint64

	DBOK             bool
	DBErr            string
	DBSize           int64
	WALSize          int64
	JournalMode      string
	PageCount        int64
	FreelistCount    int64
	IntegrityChecked bool
	IntegrityCheckAt time.Time
	IntegrityOK      bool
	IntegrityErr     string

	SiteOK      bool
	SiteStatus  int
	SiteLatency time.Duration
	SiteErr     string

	AppOK      bool
	AppLatency time.Duration
	AppErr     string
}

type Collector interface {
	Collect(ctx context.Context) (Snapshot, error)
	QuickCheck(ctx context.Context) error
}

type systemCollector struct {
	db             *sql.DB
	dbPath         string
	gate           *maintenance.Gate
	httpClient     *http.Client
	siteURL        string
	appHealthURL   string
	siteAttempts   int
	appAttempts    int
	startedAt      time.Time
	now            func() time.Time
	cpuSampleDelay time.Duration

	mu      sync.Mutex
	prevCPU cpuSample
	hasPrev bool
}

func newSystemCollector(cfg Config, db *sql.DB, gate *maintenance.Gate) *systemCollector {
	return &systemCollector{
		db:             db,
		dbPath:         cfg.DBPath,
		gate:           gate,
		httpClient:     &http.Client{Timeout: cfg.HTTPTimeout},
		siteURL:        cfg.SiteURL,
		appHealthURL:   cfg.AppHealthURL,
		siteAttempts:   cfg.SiteAttempts,
		appAttempts:    cfg.AppAttempts,
		startedAt:      time.Now(),
		now:            time.Now,
		cpuSampleDelay: time.Second,
	}
}

func (c *systemCollector) Collect(ctx context.Context) (Snapshot, error) {
	now := c.now()
	snapshot := Snapshot{
		CollectedAt: now,
		AppUptime:   now.Sub(c.startedAt),
	}

	if uptime, err := readUptime(); err != nil {
		snapshot.HostUptimeErr = err.Error()
	} else {
		snapshot.HostUptime = uptime
	}

	if load, err := readLoadAvg(); err != nil {
		snapshot.LoadOK = false
	} else {
		snapshot.LoadOK = true
		snapshot.Load1, snapshot.Load5, snapshot.Load15 = load[0], load[1], load[2]
	}

	if memory, err := readMemory(); err != nil {
		snapshot.MemErr = err.Error()
	} else {
		snapshot.MemOK = true
		snapshot.MemTotal = memory.total
		snapshot.MemAvailable = memory.available
		snapshot.SwapTotal = memory.swapTotal
		snapshot.SwapFree = memory.swapFree
	}

	if total, free, err := diskUsage(filepath.Dir(c.dbPath)); err != nil {
		snapshot.DiskErr = err.Error()
	} else {
		snapshot.DiskOK = true
		snapshot.DiskTotal = total
		snapshot.DiskFree = free
	}

	if usage, ok := c.cpuUsage(ctx); ok {
		snapshot.CPUOK = true
		snapshot.CPUPercent = usage
	}

	if !c.enterRead() {
		snapshot.Skipped = true
		return snapshot, nil
	}
	c.collectDatabase(ctx, &snapshot)
	c.leaveRead()

	status, latency, err := c.checkURL(ctx, c.siteURL, c.siteAttempts)
	snapshot.SiteOK = err == nil
	snapshot.SiteStatus = status
	snapshot.SiteLatency = latency
	if err != nil {
		snapshot.SiteErr = err.Error()
	}

	status, latency, err = c.checkURL(ctx, c.appHealthURL, c.appAttempts)
	snapshot.AppOK = err == nil
	snapshot.AppLatency = latency
	if err != nil {
		snapshot.AppErr = err.Error()
	}

	if c.gate != nil && c.gate.Active() {
		snapshot.Skipped = true
	}

	return snapshot, nil
}

func (c *systemCollector) enterRead() bool {
	return c.gate == nil || c.gate.TryRead()
}

func (c *systemCollector) leaveRead() {
	if c.gate != nil {
		c.gate.ReadUnlock()
	}
}

func (c *systemCollector) collectDatabase(ctx context.Context, snapshot *Snapshot) {
	if info, err := os.Stat(c.dbPath); err != nil {
		snapshot.DBErr = fmt.Sprintf("read database file: %v", err)
	} else {
		snapshot.DBSize = info.Size()
	}
	if info, err := os.Stat(c.dbPath + "-wal"); err == nil {
		snapshot.WALSize = info.Size()
	}

	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var one int
	if err := c.db.QueryRowContext(dbCtx, `SELECT 1`).Scan(&one); err != nil {
		snapshot.DBErr = fmt.Sprintf("database is not readable: %v", err)
		return
	}
	if err := c.db.QueryRowContext(dbCtx, `PRAGMA journal_mode`).Scan(&snapshot.JournalMode); err != nil {
		snapshot.DBErr = fmt.Sprintf("read journal mode: %v", err)
		return
	}
	if err := c.db.QueryRowContext(dbCtx, `PRAGMA page_count`).Scan(&snapshot.PageCount); err != nil {
		snapshot.DBErr = fmt.Sprintf("read page count: %v", err)
		return
	}
	if err := c.db.QueryRowContext(dbCtx, `PRAGMA freelist_count`).Scan(&snapshot.FreelistCount); err != nil {
		snapshot.DBErr = fmt.Sprintf("read freelist count: %v", err)
		return
	}

	snapshot.DBOK = true
	snapshot.DBErr = ""
}

func (c *systemCollector) QuickCheck(ctx context.Context) error {
	if !c.enterRead() {
		return errMaintenance
	}
	defer c.leaveRead()

	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	rows, err := c.db.QueryContext(ctx, `PRAGMA quick_check(1)`)
	if err != nil {
		return fmt.Errorf("quick_check: %w", err)
	}
	defer rows.Close()

	var failures []string
	for rows.Next() {
		var result string
		if err := rows.Scan(&result); err != nil {
			return fmt.Errorf("read quick_check result: %w", err)
		}
		if result != "ok" {
			failures = append(failures, result)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate quick_check result: %w", err)
	}
	if len(failures) > 0 {
		return fmt.Errorf("quick_check: %s", strings.Join(failures, "; "))
	}
	return nil
}

func (c *systemCollector) cpuUsage(ctx context.Context) (float64, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	current, err := readCPU()
	if err != nil {
		return 0, false
	}

	if !c.hasPrev {
		c.prevCPU = current
		c.hasPrev = true

		if c.cpuSampleDelay > 0 {
			timer := time.NewTimer(c.cpuSampleDelay)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				return 0, false
			case <-timer.C:
			}
		}

		next, err := readCPU()
		if err != nil {
			return 0, false
		}
		current = next
	}

	usage := cpuPercent(c.prevCPU, current)
	c.prevCPU = current
	return usage, true
}

func (c *systemCollector) checkURL(ctx context.Context, target string, attempts int) (int, time.Duration, error) {
	if strings.TrimSpace(target) == "" {
		return 0, 0, nil
	}
	if attempts < 1 {
		attempts = 1
	}

	var lastStatus int
	var lastLatency time.Duration
	var lastErr error

	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return lastStatus, lastLatency, ctx.Err()
			case <-time.After(time.Second):
			}
		}

		requestCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		started := time.Now()
		request, err := http.NewRequestWithContext(requestCtx, http.MethodGet, target, nil)
		if err != nil {
			cancel()
			lastErr = err
			continue
		}
		request.Header.Set("User-Agent", "food-service-monitor/1.0")

		response, err := c.httpClient.Do(request)
		lastLatency = time.Since(started)
		if err != nil {
			cancel()
			lastErr = err
			continue
		}

		lastStatus = response.StatusCode
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
		response.Body.Close()
		cancel()

		if response.StatusCode >= 200 && response.StatusCode < 400 {
			return response.StatusCode, lastLatency, nil
		}
		lastErr = fmt.Errorf("HTTP %d %s", response.StatusCode, http.StatusText(response.StatusCode))
	}

	if lastErr == nil {
		lastErr = errors.New("request failed")
	}
	return lastStatus, lastLatency, lastErr
}

func readCPU() (cpuSample, error) {
	file, err := os.Open("/proc/stat")
	if err != nil {
		return cpuSample{}, err
	}
	defer file.Close()
	return parseProcStat(file)
}

func readMemory() (memoryInfo, error) {
	file, err := os.Open("/proc/meminfo")
	if err != nil {
		return memoryInfo{}, err
	}
	defer file.Close()
	return parseMemInfo(file)
}

func readLoadAvg() ([3]float64, error) {
	file, err := os.Open("/proc/loadavg")
	if err != nil {
		return [3]float64{}, err
	}
	defer file.Close()
	return parseLoadAvg(file)
}

func readUptime() (time.Duration, error) {
	file, err := os.Open("/proc/uptime")
	if err != nil {
		return 0, err
	}
	defer file.Close()
	return parseUptime(file)
}

func diskUsage(path string) (uint64, uint64, error) {
	if path == "" {
		path = "."
	}
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil {
		return 0, 0, err
	}
	total := uint64(stat.Blocks) * uint64(stat.Bsize)
	free := uint64(stat.Bavail) * uint64(stat.Bsize)
	return total, free, nil
}
