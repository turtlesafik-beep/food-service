package monitoring

import (
	"context"
	"errors"
	"io"
	"log"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"food-service/internal/maintenance"
	"food-service/internal/notifications"
)

type sentMessage struct {
	ChatID int64
	Text   string
}

type editMessage struct {
	ChatID    int64
	MessageID int64
	Text      string
}

type pinMessage struct {
	ChatID    int64
	MessageID int64
}

type fakeTelegram struct {
	mu sync.Mutex

	nextID int64

	panelSends []sentMessage
	alertSends []sentMessage
	edits      []editMessage
	pins       []pinMessage
	unpins     []pinMessage

	sendErr error
	editErr error
	pinErr  error
}

func (f *fakeTelegram) SendMessage(ctx context.Context, chatID int64, text string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.sendErr != nil {
		return f.sendErr
	}
	f.alertSends = append(f.alertSends, sentMessage{ChatID: chatID, Text: text})
	return nil
}

func (f *fakeTelegram) SendMessageReturningID(
	ctx context.Context,
	chatID int64,
	text string,
	disableNotification bool,
) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.sendErr != nil {
		return 0, f.sendErr
	}
	f.nextID++
	f.panelSends = append(f.panelSends, sentMessage{ChatID: chatID, Text: text})
	return f.nextID, nil
}

func (f *fakeTelegram) EditMessageText(
	ctx context.Context,
	chatID, messageID int64,
	text string,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.editErr != nil {
		return f.editErr
	}
	f.edits = append(f.edits, editMessage{ChatID: chatID, MessageID: messageID, Text: text})
	return nil
}

func (f *fakeTelegram) PinChatMessage(
	ctx context.Context,
	chatID, messageID int64,
	disableNotification bool,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.pinErr != nil {
		return f.pinErr
	}
	f.pins = append(f.pins, pinMessage{ChatID: chatID, MessageID: messageID})
	return nil
}

func (f *fakeTelegram) UnpinChatMessage(ctx context.Context, chatID, messageID int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.unpins = append(f.unpins, pinMessage{ChatID: chatID, MessageID: messageID})
	return nil
}

func (f *fakeTelegram) snapshot() (panelSends, alertSends []sentMessage, edits []editMessage, pins, unpins []pinMessage) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]sentMessage(nil), f.panelSends...),
		append([]sentMessage(nil), f.alertSends...),
		append([]editMessage(nil), f.edits...),
		append([]pinMessage(nil), f.pins...),
		append([]pinMessage(nil), f.unpins...)
}

type fakeCollector struct {
	mu sync.Mutex

	snapshot    Snapshot
	collectErr  error
	quickErr    error
	collectCall int
	quickCall   int
}

func (f *fakeCollector) Collect(ctx context.Context) (Snapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.collectCall++
	return f.snapshot, f.collectErr
}

func (f *fakeCollector) QuickCheck(ctx context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.quickCall++
	return f.quickErr
}

func (f *fakeCollector) setSnapshot(snapshot Snapshot) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.snapshot = snapshot
}

func TestMonitorCreatesPanelsAndEditsOnNextCycle(t *testing.T) {
	cfg := testConfig(t, []int64{101, 202})
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, monitorTimeZone)
	client := &fakeTelegram{}
	collector := &fakeCollector{snapshot: healthySnapshot(now)}
	monitor := newTestMonitor(t, cfg, client, collector, now, nil)

	monitor.cycle(context.Background())

	panels, alerts, edits, pins, _ := client.snapshot()
	if len(panels) != 2 {
		t.Fatalf("panel sends = %d, want 2", len(panels))
	}
	if len(pins) != 2 {
		t.Fatalf("pins = %d, want 2", len(pins))
	}
	if len(edits) != 0 {
		t.Fatalf("edits = %d, want 0 on first cycle", len(edits))
	}
	if len(alerts) != 0 {
		t.Fatalf("alerts = %d, want 0", len(alerts))
	}
	if !strings.Contains(panels[0].Text, "Мониторинг сервера") ||
		!strings.Contains(panels[0].Text, "Проверка:") {
		t.Fatalf("unexpected panel text: %q", panels[0].Text)
	}

	state, err := loadState(cfg.StatePath)
	if err != nil {
		t.Fatalf("load state: %v", err)
	}
	if len(state.Panels) != 2 {
		t.Fatalf("stored panels = %d, want 2", len(state.Panels))
	}

	monitor.cycle(context.Background())

	_, _, edits, _, _ = client.snapshot()
	if len(edits) != 2 {
		t.Fatalf("edits after second cycle = %d, want 2", len(edits))
	}
	if edits[0].MessageID == 0 {
		t.Fatalf("edit used empty message id")
	}
}

func TestMonitorContinuesEditingAfterRestart(t *testing.T) {
	cfg := testConfig(t, []int64{101})
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, monitorTimeZone)

	firstClient := &fakeTelegram{}
	first := newTestMonitor(
		t,
		cfg,
		firstClient,
		&fakeCollector{snapshot: healthySnapshot(now)},
		now,
		nil,
	)
	first.cycle(context.Background())

	panels, _, _, _, _ := firstClient.snapshot()
	if len(panels) != 1 {
		t.Fatalf("initial panel sends = %d, want 1", len(panels))
	}

	secondClient := &fakeTelegram{}
	second := newTestMonitor(
		t,
		cfg,
		secondClient,
		&fakeCollector{snapshot: healthySnapshot(now.Add(time.Hour))},
		now.Add(time.Hour),
		nil,
	)
	second.cycle(context.Background())

	secondPanels, _, edits, _, _ := secondClient.snapshot()
	if len(secondPanels) != 0 {
		t.Fatalf("new panel sent after restart: %d", len(secondPanels))
	}
	if len(edits) != 1 {
		t.Fatalf("edits after restart = %d, want 1", len(edits))
	}
	if edits[0].MessageID != 1 {
		t.Fatalf("edited message id = %d, want 1", edits[0].MessageID)
	}
}

func TestMonitorRecreatesDeletedPanel(t *testing.T) {
	cfg := testConfig(t, []int64{101})
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, monitorTimeZone)
	client := &fakeTelegram{}
	collector := &fakeCollector{snapshot: healthySnapshot(now)}
	monitor := newTestMonitor(t, cfg, client, collector, now, nil)

	monitor.cycle(context.Background())
	client.mu.Lock()
	client.editErr = &notifications.APIError{
		Code:        400,
		Description: "Bad Request: message to edit not found",
	}
	client.mu.Unlock()

	monitor.cycle(context.Background())

	panels, _, _, pins, unpins := client.snapshot()
	if len(panels) != 2 {
		t.Fatalf("panel sends = %d, want 2 (initial + recreated)", len(panels))
	}
	if len(pins) != 2 {
		t.Fatalf("pins = %d, want 2", len(pins))
	}
	if len(unpins) != 1 {
		t.Fatalf("unpins = %d, want 1", len(unpins))
	}

	state, err := loadState(cfg.StatePath)
	if err != nil {
		t.Fatalf("load state: %v", err)
	}
	panel := state.Panels[panelKey(101)]
	if panel == nil || panel.MessageID != 2 {
		t.Fatalf("stored panel = %+v, want message 2", panel)
	}
}

func TestMonitorDoesNotDuplicateOnTemporaryEditError(t *testing.T) {
	cfg := testConfig(t, []int64{101})
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, monitorTimeZone)
	client := &fakeTelegram{}
	monitor := newTestMonitor(
		t,
		cfg,
		client,
		&fakeCollector{snapshot: healthySnapshot(now)},
		now,
		nil,
	)

	monitor.cycle(context.Background())
	client.mu.Lock()
	client.editErr = &notifications.APIError{Code: 500, Description: "temporary"}
	client.mu.Unlock()

	monitor.cycle(context.Background())

	panels, _, _, _, _ := client.snapshot()
	if len(panels) != 1 {
		t.Fatalf("panel sends = %d, want 1 (no duplicate)", len(panels))
	}

	client.mu.Lock()
	client.editErr = nil
	client.mu.Unlock()
	monitor.cycle(context.Background())

	_, _, edits, _, _ := client.snapshot()
	if len(edits) != 1 {
		t.Fatalf("edits after recovery = %d, want 1", len(edits))
	}
	if edits[0].MessageID != 1 {
		t.Fatalf("edit message id = %d, want 1", edits[0].MessageID)
	}
}

func TestBlockedPanelIsSkippedAndRecoveredByStart(t *testing.T) {
	cfg := testConfig(t, []int64{101})
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, monitorTimeZone)
	client := &fakeTelegram{}
	collector := &fakeCollector{snapshot: healthySnapshot(now)}
	monitor := newTestMonitor(t, cfg, client, collector, now, nil)

	monitor.cycle(context.Background())

	client.mu.Lock()
	client.editErr = &notifications.APIError{
		Code:        403,
		Description: "Forbidden: bot was blocked by the user",
	}
	client.mu.Unlock()
	monitor.cycle(context.Background())

	state, err := loadState(cfg.StatePath)
	if err != nil {
		t.Fatalf("load state: %v", err)
	}
	if panel := state.Panels[panelKey(101)]; panel == nil || !panel.Blocked {
		t.Fatalf("panel is not marked blocked: %+v", panel)
	}

	_, _, edits, _, _ := client.snapshot()
	editsBefore := len(edits)
	monitor.cycle(context.Background())
	_, _, edits, _, _ = client.snapshot()
	if len(edits) != editsBefore {
		t.Fatalf("blocked panel was edited again: %d -> %d", editsBefore, len(edits))
	}

	client.mu.Lock()
	client.editErr = nil
	client.mu.Unlock()

	pinned, err := monitor.EnsurePanel(context.Background(), 101)
	if err != nil {
		t.Fatalf("ensure panel after start: %v", err)
	}
	if !pinned {
		t.Fatalf("panel must be pinned after recovery")
	}
	_, _, edits, _, _ = client.snapshot()
	if len(edits) != editsBefore+1 {
		t.Fatalf("start did not edit recovered panel: %d -> %d", editsBefore, len(edits))
	}
}

func TestEnsurePanelOnStartIsIdempotent(t *testing.T) {
	cfg := testConfig(t, []int64{101})
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, monitorTimeZone)
	client := &fakeTelegram{}
	collector := &fakeCollector{snapshot: healthySnapshot(now)}
	monitor := newTestMonitor(t, cfg, client, collector, now, nil)

	pinned, err := monitor.EnsurePanel(context.Background(), 101)
	if err != nil {
		t.Fatalf("ensure panel: %v", err)
	}
	if !pinned {
		t.Fatalf("new panel must be pinned")
	}

	panels, _, _, pins, _ := client.snapshot()
	if len(panels) != 1 || len(pins) != 1 {
		t.Fatalf("initial panel sends/pins = %d/%d, want 1/1", len(panels), len(pins))
	}

	pinned, err = monitor.EnsurePanel(context.Background(), 101)
	if err != nil {
		t.Fatalf("ensure panel second time: %v", err)
	}
	if !pinned {
		t.Fatalf("existing panel must stay pinned")
	}

	panels, _, edits, pins, _ := client.snapshot()
	if len(panels) != 1 {
		t.Fatalf("duplicate panel created: %d", len(panels))
	}
	if len(edits) != 1 {
		t.Fatalf("existing panel edits = %d, want 1", len(edits))
	}
	if len(pins) != 1 {
		t.Fatalf("unexpected extra pin: %d", len(pins))
	}
}

func TestProblemAlertsOnlyOnTransition(t *testing.T) {
	cfg := testConfig(t, []int64{101})
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, monitorTimeZone)
	client := &fakeTelegram{}
	collector := &fakeCollector{snapshot: healthySnapshot(now)}
	monitor := newTestMonitor(t, cfg, client, collector, now, nil)

	low := healthySnapshot(now)
	low.DiskFree = 2 * 1024 * 1024 * 1024
	collector.setSnapshot(low)
	monitor.cycle(context.Background())

	_, alerts, _, _, _ := client.snapshot()
	if len(alerts) != 1 {
		t.Fatalf("alerts = %d, want 1", len(alerts))
	}
	if !strings.Contains(alerts[0].Text, "Проблема: диск") {
		t.Fatalf("unexpected alert: %q", alerts[0].Text)
	}

	monitor.cycle(context.Background())
	_, alerts, _, _, _ = client.snapshot()
	if len(alerts) != 1 {
		t.Fatalf("duplicate disk alert: %d", len(alerts))
	}

	// Above the warning threshold but below the recovery threshold: the
	// problem must stay active, with no new alert.
	recovering := healthySnapshot(now)
	recovering.DiskFree = 3500 * 1024 * 1024
	collector.setSnapshot(recovering)
	monitor.cycle(context.Background())

	_, alerts, edits, _, _ := client.snapshot()
	if len(alerts) != 1 {
		t.Fatalf("premature recovery alert: %d", len(alerts))
	}
	if !strings.Contains(edits[len(edits)-1].Text, "восстановление после") {
		t.Fatalf("panel does not show recovery threshold: %q", edits[len(edits)-1].Text)
	}

	normal := healthySnapshot(now)
	normal.DiskFree = 4500 * 1024 * 1024
	collector.setSnapshot(normal)
	monitor.cycle(context.Background())

	_, alerts, _, _, _ = client.snapshot()
	if len(alerts) != 2 {
		t.Fatalf("alerts after recovery = %d, want 2", len(alerts))
	}
	if !strings.Contains(alerts[1].Text, "Восстановлено: диск") {
		t.Fatalf("unexpected recovery alert: %q", alerts[1].Text)
	}
}

func TestMemoryProblemAndRecovery(t *testing.T) {
	cfg := testConfig(t, []int64{101})
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, monitorTimeZone)
	client := &fakeTelegram{}
	collector := &fakeCollector{snapshot: healthySnapshot(now)}
	monitor := newTestMonitor(t, cfg, client, collector, now, nil)

	low := healthySnapshot(now)
	low.MemAvailable = 150 * 1024 * 1024
	collector.setSnapshot(low)
	monitor.cycle(context.Background())
	_, alerts, _, _, _ := client.snapshot()
	if len(alerts) != 1 || !strings.Contains(alerts[0].Text, "Проблема: память") {
		t.Fatalf("unexpected memory alert: %+v", alerts)
	}

	normal := healthySnapshot(now)
	normal.MemAvailable = 400 * 1024 * 1024
	collector.setSnapshot(normal)
	monitor.cycle(context.Background())
	_, alerts, _, _, _ = client.snapshot()
	if len(alerts) != 2 || !strings.Contains(alerts[1].Text, "Восстановлено: память") {
		t.Fatalf("unexpected memory recovery: %+v", alerts)
	}
}

func TestCPUDoesNotCreateAlerts(t *testing.T) {
	cfg := testConfig(t, []int64{101})
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, monitorTimeZone)
	client := &fakeTelegram{}
	snapshot := healthySnapshot(now)
	snapshot.CPUPercent = 100
	snapshot.Load1 = 12
	snapshot.Load5 = 10
	snapshot.Load15 = 8
	monitor := newTestMonitor(
		t,
		cfg,
		client,
		&fakeCollector{snapshot: snapshot},
		now,
		nil,
	)

	monitor.cycle(context.Background())

	_, alerts, _, _, _ := client.snapshot()
	if len(alerts) != 0 {
		t.Fatalf("CPU produced alerts: %+v", alerts)
	}
}

func TestGateSkipsCycle(t *testing.T) {
	cfg := testConfig(t, []int64{101})
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, monitorTimeZone)
	client := &fakeTelegram{}
	collector := &fakeCollector{snapshot: healthySnapshot(now)}
	gate := maintenance.New()
	monitor := newTestMonitor(t, cfg, client, collector, now, gate)

	gate.Lock()
	monitor.cycle(context.Background())
	panels, _, _, _, _ := client.snapshot()
	if len(panels) != 0 {
		t.Fatalf("panel sent during maintenance: %d", len(panels))
	}
	gate.Unlock()

	monitor.cycle(context.Background())
	panels, _, _, _, _ = client.snapshot()
	if len(panels) != 1 {
		t.Fatalf("panel not sent after maintenance: %d", len(panels))
	}
}

func TestRenderPanelShowsAllSections(t *testing.T) {
	cfg := testConfig(t, []int64{101})
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, monitorTimeZone)
	text := renderPanel(cfg, healthySnapshot(now))

	for _, expected := range []string{
		"Мониторинг сервера",
		"Проверка:",
		"CPU:",
		"RAM:",
		"Swap:",
		"Диск:",
		"Uptime сервера:",
		"Uptime приложения:",
		"SQLite:",
		"Целостность БД:",
		"Сайт:",
		"Приложение:",
		"Проблемы",
	} {
		if !strings.Contains(text, expected) {
			t.Fatalf("panel does not contain %q:\n%s", expected, text)
		}
	}
}

func TestProblemStateSurvivesRestart(t *testing.T) {
	cfg := testConfig(t, []int64{101})
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, monitorTimeZone)
	low := healthySnapshot(now)
	low.DiskFree = 2 * 1024 * 1024 * 1024

	firstClient := &fakeTelegram{}
	first := newTestMonitor(
		t,
		cfg,
		firstClient,
		&fakeCollector{snapshot: low},
		now,
		nil,
	)
	first.cycle(context.Background())
	_, alerts, _, _, _ := firstClient.snapshot()
	if len(alerts) != 1 {
		t.Fatalf("initial alerts = %d, want 1", len(alerts))
	}

	secondClient := &fakeTelegram{}
	second := newTestMonitor(
		t,
		cfg,
		secondClient,
		&fakeCollector{snapshot: low},
		now.Add(time.Hour),
		nil,
	)
	second.cycle(context.Background())
	_, alerts, _, _, _ = secondClient.snapshot()
	if len(alerts) != 0 {
		t.Fatalf("problem repeated after restart: %d alerts", len(alerts))
	}
}

func TestPinFailureIsRetriedWithoutDuplicatePanel(t *testing.T) {
	cfg := testConfig(t, []int64{101})
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, monitorTimeZone)
	client := &fakeTelegram{pinErr: errors.New("temporary pin failure")}
	monitor := newTestMonitor(
		t,
		cfg,
		client,
		&fakeCollector{snapshot: healthySnapshot(now)},
		now,
		nil,
	)

	monitor.cycle(context.Background())
	panels, _, _, pins, _ := client.snapshot()
	if len(panels) != 1 || len(pins) != 0 {
		t.Fatalf("initial sends/pins = %d/%d, want 1/0", len(panels), len(pins))
	}

	state, err := loadState(cfg.StatePath)
	if err != nil {
		t.Fatalf("load state: %v", err)
	}
	if panel := state.Panels[panelKey(101)]; panel == nil || panel.Pinned {
		t.Fatalf("panel must be stored as not pinned: %+v", panel)
	}

	client.mu.Lock()
	client.pinErr = nil
	client.mu.Unlock()
	monitor.cycle(context.Background())

	panels, _, _, pins, _ = client.snapshot()
	if len(panels) != 1 {
		t.Fatalf("duplicate panel after pin retry: %d", len(panels))
	}
	if len(pins) != 1 {
		t.Fatalf("pin retry calls = %d, want 1", len(pins))
	}
	state, err = loadState(cfg.StatePath)
	if err != nil {
		t.Fatalf("load state: %v", err)
	}
	if panel := state.Panels[panelKey(101)]; panel == nil || !panel.Pinned {
		t.Fatalf("panel was not marked pinned: %+v", panel)
	}
}

func TestSiteProblemAndRecovery(t *testing.T) {
	cfg := testConfig(t, []int64{101})
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, monitorTimeZone)
	client := &fakeTelegram{}
	collector := &fakeCollector{snapshot: healthySnapshot(now)}
	monitor := newTestMonitor(t, cfg, client, collector, now, nil)

	down := healthySnapshot(now)
	down.SiteOK = false
	down.SiteErr = "timeout"
	collector.setSnapshot(down)
	monitor.cycle(context.Background())
	_, alerts, _, _, _ := client.snapshot()
	if len(alerts) != 1 || !strings.Contains(alerts[0].Text, "Проблема: сайт") {
		t.Fatalf("unexpected site alert: %+v", alerts)
	}

	collector.setSnapshot(healthySnapshot(now))
	monitor.cycle(context.Background())
	_, alerts, _, _, _ = client.snapshot()
	if len(alerts) != 2 || !strings.Contains(alerts[1].Text, "Восстановлено: сайт") {
		t.Fatalf("unexpected site recovery: %+v", alerts)
	}
}

func TestIntegrityFailureAndRecovery(t *testing.T) {
	cfg := testConfig(t, []int64{101})
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, monitorTimeZone)
	current := now
	client := &fakeTelegram{}
	collector := &fakeCollector{
		snapshot: healthySnapshot(now),
		quickErr: errors.New("database disk image is malformed"),
	}
	monitor := newMonitor(
		cfg,
		client,
		collector,
		log.New(io.Discard, "", 0),
		func() time.Time { return current },
		nil,
	)

	monitor.cycle(context.Background())
	_, alerts, _, _, _ := client.snapshot()
	if len(alerts) != 1 || !strings.Contains(alerts[0].Text, "Проблема: целостность SQLite") {
		t.Fatalf("unexpected integrity alert: %+v", alerts)
	}

	collector.mu.Lock()
	collector.quickErr = nil
	collector.mu.Unlock()
	current = current.Add(time.Hour)
	monitor.cycle(context.Background())

	_, alerts, _, _, _ = client.snapshot()
	if len(alerts) != 2 || !strings.Contains(alerts[1].Text, "Восстановлено: целостность SQLite") {
		t.Fatalf("unexpected integrity recovery: %+v", alerts)
	}
}

func TestStartRecreatesPanelWhenOldChatIsUnavailable(t *testing.T) {
	cfg := testConfig(t, []int64{101})
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, monitorTimeZone)
	client := &fakeTelegram{}
	monitor := newTestMonitor(
		t,
		cfg,
		client,
		&fakeCollector{snapshot: healthySnapshot(now)},
		now,
		nil,
	)

	monitor.cycle(context.Background())

	client.mu.Lock()
	client.editErr = &notifications.APIError{
		Code:        403,
		Description: "Forbidden: chat not found",
	}
	client.mu.Unlock()

	pinned, err := monitor.EnsurePanel(context.Background(), 101)
	if err != nil {
		t.Fatalf("ensure panel after start: %v", err)
	}
	if !pinned {
		t.Fatalf("recreated panel must be pinned")
	}

	panels, _, _, pins, _ := client.snapshot()
	if len(panels) != 2 || len(pins) != 2 {
		t.Fatalf("panel sends/pins = %d/%d, want 2/2", len(panels), len(pins))
	}
	state, err := loadState(cfg.StatePath)
	if err != nil {
		t.Fatalf("load state: %v", err)
	}
	panel := state.Panels[panelKey(101)]
	if panel == nil || panel.Blocked || panel.MessageID != 2 {
		t.Fatalf("unexpected panel after recreation: %+v", panel)
	}
}

func testConfig(t *testing.T, recipients []int64) Config {
	t.Helper()
	dir := t.TempDir()
	return Config{
		BotToken:          "TEST_TOKEN",
		Recipients:        recipients,
		DBPath:            filepath.Join(dir, "orders.db"),
		StatePath:         filepath.Join(dir, "monitor-state.json"),
		SiteURL:           "http://site.test/api/settings",
		AppHealthURL:      "http://app.test/health",
		Interval:          time.Hour,
		IntegrityInterval: 24 * time.Hour,
		DiskFreeBytes:     3 * 1024 * 1024 * 1024,
		DiskRecoverBytes:  4 * 1024 * 1024 * 1024,
		MemAvailableBytes: 200 * 1024 * 1024,
		MemRecoverBytes:   350 * 1024 * 1024,
		HTTPTimeout:       time.Second,
		SiteAttempts:      1,
		AppAttempts:       1,
	}
}

func newTestMonitor(
	t *testing.T,
	cfg Config,
	client TelegramClient,
	collector Collector,
	now time.Time,
	gate *maintenance.Gate,
) *Monitor {
	t.Helper()
	return newMonitor(
		cfg,
		client,
		collector,
		log.New(io.Discard, "", 0),
		func() time.Time { return now },
		gate,
	)
}

func healthySnapshot(now time.Time) Snapshot {
	return Snapshot{
		CollectedAt:      now,
		HostUptime:       48 * time.Hour,
		AppUptime:        time.Hour,
		CPUOK:            true,
		CPUPercent:       42,
		LoadOK:           true,
		Load1:            0.8,
		Load5:            0.6,
		Load15:           0.5,
		MemOK:            true,
		MemTotal:         2 * 1024 * 1024 * 1024,
		MemAvailable:     1024 * 1024 * 1024,
		SwapTotal:        0,
		SwapFree:         0,
		DiskOK:           true,
		DiskTotal:        25 * 1024 * 1024 * 1024,
		DiskFree:         10 * 1024 * 1024 * 1024,
		DBOK:             true,
		DBSize:           1024 * 1024,
		WALSize:          1024,
		JournalMode:      "wal",
		PageCount:        100,
		IntegrityChecked: true,
		IntegrityCheckAt: now.Add(-time.Hour),
		IntegrityOK:      true,
		SiteOK:           true,
		SiteStatus:       200,
		SiteLatency:      50 * time.Millisecond,
		AppOK:            true,
		AppLatency:       2 * time.Millisecond,
	}
}
