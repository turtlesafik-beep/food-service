package monitoring

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"os"
	"strconv"
	"sync"
	"time"

	"food-service/internal/maintenance"
	"food-service/internal/notifications"
)

const (
	panelOperationTimeout = 30 * time.Second
	panelCollectTimeout   = 8 * time.Second
)

type TelegramClient interface {
	SendMessage(ctx context.Context, chatID int64, text string) error
	SendMessageReturningID(
		ctx context.Context,
		chatID int64,
		text string,
		disableNotification bool,
	) (int64, error)
	EditMessageText(ctx context.Context, chatID, messageID int64, text string) error
	PinChatMessage(ctx context.Context, chatID, messageID int64, disableNotification bool) error
	UnpinChatMessage(ctx context.Context, chatID, messageID int64) error
}

type Monitor struct {
	cfg       Config
	client    TelegramClient
	collector Collector
	gate      *maintenance.Gate
	logger    *log.Logger
	now       func() time.Time
	startedAt time.Time

	mu           sync.Mutex
	state        State
	lastText     string
	lastSnapshot Snapshot

	collectMu sync.Mutex
}

// New builds the production monitor. A state-file problem is logged and the
// monitor starts with an empty state rather than taking the storefront down.
func New(cfg Config, db *sql.DB, gate *maintenance.Gate) (*Monitor, error) {
	if err := validateConfig(cfg); err != nil {
		return nil, err
	}

	client := notifications.NewClient(cfg.BotToken)
	collector := newSystemCollector(cfg, db, gate)
	return newMonitor(cfg, client, collector, log.Default(), time.Now, gate), nil
}

func newMonitor(
	cfg Config,
	client TelegramClient,
	collector Collector,
	logger *log.Logger,
	now func() time.Time,
	gate *maintenance.Gate,
) *Monitor {
	if now == nil {
		now = time.Now
	}
	if logger == nil {
		logger = log.Default()
	}
	if cfg.HTTPTimeout <= 0 {
		cfg.HTTPTimeout = defaultHTTPTimeout
	}
	if cfg.Interval <= 0 {
		cfg.Interval = defaultInterval
	}
	if cfg.SiteAttempts <= 0 {
		cfg.SiteAttempts = defaultSiteAttempts
	}
	if cfg.AppAttempts <= 0 {
		cfg.AppAttempts = defaultAppAttempts
	}

	state, err := loadState(cfg.StatePath)
	if err != nil {
		logger.Printf("monitoring: load state: %v; starting with empty state", err)
		if cfg.StatePath != "" {
			backupPath := cfg.StatePath + ".corrupt-" + strconv.FormatInt(now().Unix(), 10)
			if renameErr := os.Rename(cfg.StatePath, backupPath); renameErr != nil &&
				!errors.Is(renameErr, os.ErrNotExist) {
				logger.Printf("monitoring: preserve broken state: %v", renameErr)
			}
		}
		state = newState()
	}

	return &Monitor{
		cfg:       cfg,
		client:    client,
		collector: collector,
		gate:      gate,
		logger:    logger,
		now:       now,
		startedAt: now(),
		state:     state,
	}
}

func (m *Monitor) Run(ctx context.Context) {
	m.logger.Printf(
		"monitoring: started for %d recipient(s), interval %s",
		len(m.cfg.Recipients),
		m.cfg.Interval,
	)

	m.cycle(ctx)

	ticker := time.NewTicker(m.cfg.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.cycle(ctx)
		}
	}
}

func (m *Monitor) cycle(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	if m.gate != nil && m.gate.Active() {
		return
	}

	snapshot, err := m.collector.Collect(ctx)
	if err != nil {
		m.logger.Printf("monitoring: collect metrics: %v", err)
		return
	}
	if snapshot.Skipped {
		return
	}
	snapshot.CollectedAt = m.now()
	if snapshot.AppUptime == 0 {
		snapshot.AppUptime = m.now().Sub(m.startedAt)
	}

	m.maybeIntegrity(ctx, &snapshot)
	if snapshot.Skipped {
		return
	}
	if m.gate != nil && m.gate.Active() {
		return
	}

	m.mu.Lock()
	m.lastSnapshot = snapshot
	current := problemsForState(m.cfg, snapshot, m.state.Problems)
	text := renderPanelWithProblems(m.cfg, snapshot, current)
	m.lastText = text

	for _, recipientID := range m.cfg.Recipients {
		key := panelKey(recipientID)
		if panel := m.state.Panels[key]; panel != nil && panel.Blocked {
			continue
		}
		if _, err := m.ensurePanelLocked(ctx, recipientID, text, false); err != nil {
			m.logger.Printf("monitoring: panel for user %d: %v", recipientID, err)
		}
	}

	alerts := m.updateProblemsLocked(snapshot, current)
	blocked := make(map[int64]bool, len(m.cfg.Recipients))
	for _, recipientID := range m.cfg.Recipients {
		if panel := m.state.Panels[panelKey(recipientID)]; panel != nil && panel.Blocked {
			blocked[recipientID] = true
		}
	}
	recipients := append([]int64(nil), m.cfg.Recipients...)

	if err := m.saveLocked(); err != nil {
		m.logger.Printf("monitoring: save state: %v", err)
	}
	m.mu.Unlock()

	m.sendAlerts(ctx, alerts, recipients, blocked)
}

func (m *Monitor) maybeIntegrity(ctx context.Context, snapshot *Snapshot) {
	m.mu.Lock()
	next := m.state.IntegrityNextAt
	m.mu.Unlock()

	now := m.now()
	if !next.IsZero() && now.Before(next) {
		m.fillIntegrityFromState(snapshot)
		return
	}
	if !snapshot.DBOK {
		m.fillIntegrityFromState(snapshot)
		return
	}

	err := m.collector.QuickCheck(ctx)
	if errors.Is(err, errMaintenance) {
		m.fillIntegrityFromState(snapshot)
		return
	}

	m.mu.Lock()
	m.state.IntegrityCheckAt = now
	if err != nil {
		// A failed check is serious. Retry sooner than the normal daily cadence,
		// while still avoiding a heavy scan on every hourly cycle.
		m.state.IntegrityNextAt = now.Add(time.Hour)
		m.state.IntegrityOK = false
		m.state.IntegrityError = err.Error()
	} else {
		m.state.IntegrityNextAt = now.Add(m.cfg.IntegrityInterval)
		m.state.IntegrityOK = true
		m.state.IntegrityError = ""
	}
	m.mu.Unlock()

	m.fillIntegrityFromState(snapshot)
}

func (m *Monitor) fillIntegrityFromState(snapshot *Snapshot) {
	m.mu.Lock()
	defer m.mu.Unlock()

	snapshot.IntegrityChecked = !m.state.IntegrityCheckAt.IsZero()
	snapshot.IntegrityCheckAt = m.state.IntegrityCheckAt
	snapshot.IntegrityOK = m.state.IntegrityOK
	snapshot.IntegrityErr = m.state.IntegrityError
}

func (m *Monitor) updateProblemsLocked(
	snapshot Snapshot,
	current map[string]problemInfo,
) []string {
	now := m.now()

	var alerts []string
	for _, key := range problemOrder {
		info, ok := current[key]
		if !ok {
			continue
		}
		old, exists := m.state.Problems[key]
		if !exists {
			alerts = append(alerts, problemAlert(info, now))
		}
		since := now
		if exists {
			since = old.Since
		}
		m.state.Problems[key] = Problem{Since: since, LastDetail: info.Detail}
	}

	for _, key := range problemOrder {
		if _, ok := current[key]; ok {
			continue
		}
		if _, exists := m.state.Problems[key]; !exists {
			continue
		}
		alerts = append(alerts, recoveryAlert(key, snapshot, now))
		delete(m.state.Problems, key)
	}

	return alerts
}

func (m *Monitor) sendAlerts(
	ctx context.Context,
	alerts []string,
	recipients []int64,
	blocked map[int64]bool,
) {
	for _, text := range alerts {
		for _, recipientID := range recipients {
			if blocked[recipientID] {
				continue
			}
			if err := m.client.SendMessage(ctx, recipientID, text); err != nil {
				m.logger.Printf("monitoring: alert to user %d: %v", recipientID, err)
			}
		}
	}
}

// EnsurePanel is called from the Telegram /start handler. It is deliberately
// idempotent: an existing panel is edited in place, and a new one is created
// only when no panel is known or Telegram says the old message is gone.
func (m *Monitor) EnsurePanel(ctx context.Context, userID int64) (bool, error) {
	if userID <= 0 {
		return false, errors.New("invalid telegram user id")
	}

	ctx, cancel := context.WithTimeout(ctx, panelOperationTimeout)
	defer cancel()

	text, err := m.panelText(ctx)
	if err != nil && !errors.Is(err, errMaintenance) {
		m.logger.Printf("monitoring: prepare panel for user %d: %v", userID, err)
	}
	if text == "" {
		text = fallbackPanelText(m.now())
	}

	m.mu.Lock()
	if panel := m.state.Panels[panelKey(userID)]; panel != nil {
		panel.Blocked = false
	}
	pinned, ensureErr := m.ensurePanelLocked(ctx, userID, text, true)
	if err := m.saveLocked(); err != nil {
		m.logger.Printf("monitoring: save state: %v", err)
	}
	m.mu.Unlock()

	return pinned, ensureErr
}

func (m *Monitor) panelText(ctx context.Context) (string, error) {
	m.mu.Lock()
	text := m.lastText
	m.mu.Unlock()
	if text != "" {
		return text, nil
	}

	m.collectMu.Lock()
	defer m.collectMu.Unlock()

	m.mu.Lock()
	text = m.lastText
	m.mu.Unlock()
	if text != "" {
		return text, nil
	}

	collectCtx, cancel := context.WithTimeout(ctx, panelCollectTimeout)
	snapshot, err := m.collector.Collect(collectCtx)
	collectErr := collectCtx.Err()
	cancel()
	if err != nil {
		return "", err
	}
	if collectErr != nil {
		return "", collectErr
	}
	if snapshot.Skipped {
		return "", errMaintenance
	}
	snapshot.CollectedAt = m.now()
	if snapshot.AppUptime == 0 {
		snapshot.AppUptime = m.now().Sub(m.startedAt)
	}
	m.fillIntegrityFromState(&snapshot)

	m.mu.Lock()
	current := problemsForState(m.cfg, snapshot, m.state.Problems)
	text = renderPanelWithProblems(m.cfg, snapshot, current)
	m.lastSnapshot = snapshot
	m.lastText = text
	m.mu.Unlock()
	return text, nil
}

func (m *Monitor) ensurePanelLocked(
	ctx context.Context,
	userID int64,
	text string,
	allowRecreate bool,
) (bool, error) {
	key := panelKey(userID)
	panel := m.state.Panels[key]

	if panel != nil && panel.MessageID != 0 && panel.ChatID == userID && !panel.Blocked {
		err := m.client.EditMessageText(ctx, userID, panel.MessageID, text)
		switch {
		case err == nil || notifications.IsMessageNotModified(err):
			panel.LastError = ""
			panel.UpdatedAt = m.now()
			if !panel.Pinned {
				if pinErr := m.client.PinChatMessage(ctx, userID, panel.MessageID, true); pinErr != nil {
					m.logger.Printf("monitoring: pin panel for user %d: %v", userID, pinErr)
				} else {
					panel.Pinned = true
				}
			}
			return panel.Pinned, nil
		case notifications.IsMessageGone(err):
			// The message was deleted or is no longer editable. Unpin it only
			// as a best effort, then create a fresh panel below.
			_ = m.client.UnpinChatMessage(ctx, userID, panel.MessageID)
		case notifications.IsChatUnavailable(err):
			if !allowRecreate {
				panel.Blocked = true
				panel.LastError = truncateError(err)
				return false, err
			}
			// The user has just pressed /start, so the current private chat
			// exists even if Telegram no longer knows the old message/chat.
			// Recreate the panel instead of leaving the user without one.
			_ = m.client.UnpinChatMessage(ctx, userID, panel.MessageID)
		default:
			panel.LastError = truncateError(err)
			return false, err
		}
	}

	if panel != nil && panel.MessageID != 0 && panel.ChatID != userID {
		_ = m.client.UnpinChatMessage(ctx, userID, panel.MessageID)
	}

	messageID, err := m.client.SendMessageReturningID(ctx, userID, text, true)
	if err != nil {
		if panel == nil {
			panel = &Panel{ChatID: userID}
			m.state.Panels[key] = panel
		}
		panel.ChatID = userID
		panel.Blocked = notifications.IsChatUnavailable(err)
		panel.LastError = truncateError(err)
		panel.UpdatedAt = m.now()
		return false, err
	}

	pinned := true
	if err := m.client.PinChatMessage(ctx, userID, messageID, true); err != nil {
		pinned = false
		m.logger.Printf("monitoring: pin new panel for user %d: %v", userID, err)
	}

	m.state.Panels[key] = &Panel{
		ChatID:    userID,
		MessageID: messageID,
		Pinned:    pinned,
		UpdatedAt: m.now(),
	}
	return pinned, nil
}

func (m *Monitor) saveLocked() error {
	return saveState(m.cfg.StatePath, m.state)
}

func panelKey(userID int64) string {
	return strconv.FormatInt(userID, 10)
}

func truncateError(err error) string {
	if err == nil {
		return ""
	}
	return truncateRunes(err.Error(), 500)
}
