package monitoring

import (
	"strings"
	"testing"
	"time"
)

func TestParseProcStat(t *testing.T) {
	sample, err := parseProcStat(strings.NewReader(
		"cpu  100 20 30 400 50 10 5 0 0 0\n" +
			"cpu0 1 2 3 4 5 6 7 8 9 10\n",
	))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if sample.total != 615 {
		t.Fatalf("total = %d, want 615", sample.total)
	}
	if sample.idle != 450 {
		t.Fatalf("idle = %d, want 450 (idle+iowait)", sample.idle)
	}

	usage := cpuPercent(cpuSample{total: 1000, idle: 400}, cpuSample{total: 2000, idle: 800})
	if usage != 60 {
		t.Fatalf("usage = %f, want 60", usage)
	}
}

func TestParseMemInfo(t *testing.T) {
	info, err := parseMemInfo(strings.NewReader(
		"MemTotal:        2048000 kB\n" +
			"MemFree:          100000 kB\n" +
			"MemAvailable:     500000 kB\n" +
			"Buffers:           10000 kB\n" +
			"Cached:           200000 kB\n" +
			"SwapTotal:       1048576 kB\n" +
			"SwapFree:         524288 kB\n",
	))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if info.total != 2048000*1024 {
		t.Fatalf("total = %d", info.total)
	}
	if info.available != 500000*1024 {
		t.Fatalf("available = %d", info.available)
	}
	if info.swapTotal != 1048576*1024 || info.swapFree != 524288*1024 {
		t.Fatalf("swap = %d/%d", info.swapTotal, info.swapFree)
	}
}

func TestParseMemInfoFallback(t *testing.T) {
	info, err := parseMemInfo(strings.NewReader(
		"MemTotal: 1000 kB\n" +
			"MemFree: 100 kB\n" +
			"Buffers: 50 kB\n" +
			"Cached: 150 kB\n",
	))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if info.available != 300*1024 {
		t.Fatalf("available = %d, want fallback sum", info.available)
	}
}

func TestParseLoadAvgAndUptime(t *testing.T) {
	load, err := parseLoadAvg(strings.NewReader("0.80 0.60 0.50 2/100 12345\n"))
	if err != nil {
		t.Fatalf("parse load: %v", err)
	}
	if load != [3]float64{0.8, 0.6, 0.5} {
		t.Fatalf("load = %v", load)
	}

	uptime, err := parseUptime(strings.NewReader("3661.50 1234.00\n"))
	if err != nil {
		t.Fatalf("parse uptime: %v", err)
	}
	if uptime != time.Hour+time.Minute+1500*time.Millisecond {
		t.Fatalf("uptime = %s", uptime)
	}
}

func TestFormatHelpers(t *testing.T) {
	if got := formatDuration(2*24*time.Hour + 3*time.Hour); got != "2 д 3 ч" {
		t.Fatalf("duration = %q", got)
	}
	if got := formatDuration(3*time.Hour + 7*time.Minute); got != "3 ч 7 м" {
		t.Fatalf("duration = %q", got)
	}
	if got := formatSize(3 * 1024 * 1024 * 1024); got != "3.00 ГБ" {
		t.Fatalf("size = %q", got)
	}
	if got := formatPercent(1000, 250); got != "25%" {
		t.Fatalf("percent = %q", got)
	}
}
