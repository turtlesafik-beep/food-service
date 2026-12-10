package monitoring

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const stateVersion = 1

type State struct {
	Version          int                `json:"version"`
	Panels           map[string]*Panel  `json:"panels"`
	Problems         map[string]Problem `json:"problems"`
	IntegrityCheckAt time.Time          `json:"integrity_check_at,omitempty"`
	IntegrityNextAt  time.Time          `json:"integrity_next_at,omitempty"`
	IntegrityOK      bool               `json:"integrity_ok"`
	IntegrityError   string             `json:"integrity_error,omitempty"`
}

type Panel struct {
	ChatID    int64     `json:"chat_id"`
	MessageID int64     `json:"message_id"`
	Pinned    bool      `json:"pinned"`
	Blocked   bool      `json:"blocked"`
	LastError string    `json:"last_error,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

type Problem struct {
	Since      time.Time `json:"since"`
	LastDetail string    `json:"last_detail,omitempty"`
}

func newState() State {
	return State{
		Version:  stateVersion,
		Panels:   make(map[string]*Panel),
		Problems: make(map[string]Problem),
	}
}

func loadState(path string) (State, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return newState(), nil
	}
	if err != nil {
		return State{}, fmt.Errorf("read monitoring state: %w", err)
	}

	var state State
	if err := json.Unmarshal(data, &state); err != nil {
		return State{}, fmt.Errorf("decode monitoring state: %w", err)
	}
	if state.Version > stateVersion {
		return State{}, fmt.Errorf("monitoring state version %d is newer than %d", state.Version, stateVersion)
	}
	if state.Panels == nil {
		state.Panels = make(map[string]*Panel)
	}
	if state.Problems == nil {
		state.Problems = make(map[string]Problem)
	}
	state.Version = stateVersion
	return state, nil
}

// saveState writes through a temporary file so a crash during an hourly update
// can never leave a truncated state file behind.
func saveState(path string, state State) error {
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("encode monitoring state: %w", err)
	}
	data = append(data, '\n')

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create monitoring state directory: %w", err)
	}

	file, err := os.CreateTemp(dir, ".monitor-state-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary monitoring state: %w", err)
	}
	tempPath := file.Name()
	defer func() {
		_ = os.Remove(tempPath)
	}()

	if err := file.Chmod(0o600); err != nil {
		file.Close()
		return fmt.Errorf("protect monitoring state: %w", err)
	}
	if _, err := file.Write(data); err != nil {
		file.Close()
		return fmt.Errorf("write monitoring state: %w", err)
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return fmt.Errorf("sync monitoring state: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close monitoring state: %w", err)
	}
	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf("replace monitoring state: %w", err)
	}
	return nil
}
