package backup

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"reflect"
	"testing"

	"food-service/internal/settings"
)

func saveTestSteps(t *testing.T, db *sql.DB, steps []settings.Step) {
	t.Helper()

	encoded, err := settings.MarshalSteps(steps)
	if err != nil {
		t.Fatalf("encode steps: %v", err)
	}
	if _, err := db.Exec(
		`UPDATE site_settings SET steps_json = ? WHERE id = 1`,
		encoded,
	); err != nil {
		t.Fatalf("save steps: %v", err)
	}
}

func readTestSteps(t *testing.T, db *sql.DB) []settings.Step {
	t.Helper()

	var raw string
	if err := db.QueryRow(
		`SELECT steps_json FROM site_settings WHERE id = 1`,
	).Scan(&raw); err != nil {
		t.Fatalf("read steps: %v", err)
	}
	return settings.ParseSteps(raw)
}

func TestBackupAndRestoreIncludesSteps(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	steps := []settings.Step{
		{Title: "Первый | Primero", Description: "Описание | Descripción"},
		{Title: "Второй | Segundo", Description: "Без перевода"},
	}
	saveTestSteps(t, env.db, steps)

	archive := buildArchive(t, env.service)

	var archived manifest
	if err := json.Unmarshal(readArchiveEntry(t, archive, "manifest.json"), &archived); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	if !reflect.DeepEqual(archived.Steps, steps) {
		t.Fatalf("archived steps = %#v, want %#v", archived.Steps, steps)
	}

	// Simulate a fresh installation that still has only schema defaults.
	if _, err := env.db.Exec(`UPDATE site_settings SET steps_json = '' WHERE id = 1`); err != nil {
		t.Fatalf("reset steps: %v", err)
	}

	applyArchive(t, env, archive)

	if restored := readTestSteps(t, env.db); !reflect.DeepEqual(restored, steps) {
		t.Fatalf("restored steps = %#v, want %#v", restored, steps)
	}
}

func TestRestoreOldArchiveWithoutStepsUsesDefaults(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	archive := buildArchive(t, env.service)

	// Simulate an archive created before the step block became editable.
	var manifestValue manifest
	if err := json.Unmarshal(readArchiveEntry(t, archive, "manifest.json"), &manifestValue); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	manifestValue.Steps = nil
	manifestData, err := json.Marshal(manifestValue)
	if err != nil {
		t.Fatalf("encode old manifest: %v", err)
	}
	archive = rewriteZip(t, archive, map[string][]byte{"manifest.json": manifestData}, nil)

	// Even a currently customized site must return to the built-in steps.
	saveTestSteps(t, env.db, []settings.Step{
		{Title: "Текущий шаг", Description: "Текущее описание"},
	})

	summary := validateArchive(t, env.service, archive)
	backupSummary, err := env.service.PrepareBackup()
	if err != nil {
		t.Fatalf("prepare safety backup: %v", err)
	}
	var safety bytes.Buffer
	if err := env.service.WriteArchive(context.Background(), backupSummary.ID, &safety); err != nil {
		t.Fatalf("write safety backup: %v", err)
	}
	if _, err := env.service.ConfirmBackup(backupSummary.ID); err != nil {
		t.Fatalf("confirm safety backup: %v", err)
	}
	if _, err := env.service.ApplyRestore(
		context.Background(), summary.ID, "ЗАМЕНИТЬ ДАННЫЕ", backupSummary.ID,
	); err != nil {
		t.Fatalf("apply old restore: %v", err)
	}

	if restored := readTestSteps(t, env.db); restored != nil {
		t.Fatalf("old archive left steps %#v, want defaults", restored)
	}
}
