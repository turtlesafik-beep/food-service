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

func saveTestStepsCopy(t *testing.T, db *sql.DB, overrides settings.StepsCopyOverrides) {
	t.Helper()

	encoded, err := settings.MarshalStepsCopyOverrides(overrides)
	if err != nil {
		t.Fatalf("encode steps copy: %v", err)
	}
	if _, err := db.Exec(
		`UPDATE site_settings SET steps_copy_json = ? WHERE id = 1`,
		encoded,
	); err != nil {
		t.Fatalf("save steps copy: %v", err)
	}
}

func readTestStepsCopy(t *testing.T, db *sql.DB) settings.StepsCopyOverrides {
	t.Helper()

	var raw string
	if err := db.QueryRow(
		`SELECT steps_copy_json FROM site_settings WHERE id = 1`,
	).Scan(&raw); err != nil {
		t.Fatalf("read steps copy: %v", err)
	}
	return settings.ParseStepsCopyOverrides(raw)
}

func stepsCopyText(value string) *string {
	return &value
}

func TestBackupAndRestoreIncludesStepsCopyOverrides(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	overrides := settings.StepsCopyOverrides{
		Eyebrow: stepsCopyText(""),
		Title:   stepsCopyText("Наш порядок | Nuestro orden"),
	}
	saveTestStepsCopy(t, env.db, overrides)

	archive := buildArchive(t, env.service)

	var archived manifest
	if err := json.Unmarshal(readArchiveEntry(t, archive, "manifest.json"), &archived); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	if archived.StepsCopy == nil || !reflect.DeepEqual(*archived.StepsCopy, overrides) {
		t.Fatalf("manifest steps copy = %#v, want %#v", archived.StepsCopy, overrides)
	}
	if archived.StepsCopy.Eyebrow == nil || *archived.StepsCopy.Eyebrow != "" {
		t.Fatalf("manifest should keep the explicitly hidden eyebrow: %#v", archived.StepsCopy)
	}

	// Simulate a fresh installation that still has only schema defaults.
	saveTestStepsCopy(t, env.db, settings.StepsCopyOverrides{
		Title: stepsCopyText("Текущий заголовок | Título actual"),
	})

	applyArchive(t, env, archive)

	if restored := readTestStepsCopy(t, env.db); !reflect.DeepEqual(restored, overrides) {
		t.Fatalf("restored steps copy = %#v, want %#v", restored, overrides)
	}
}

func TestRestoreOldArchiveWithoutStepsCopyUsesCodeDefaults(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	archive := buildArchive(t, env.service)

	// Simulate an archive created before the section heading became editable.
	var manifestValue manifest
	if err := json.Unmarshal(readArchiveEntry(t, archive, "manifest.json"), &manifestValue); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	manifestValue.StepsCopy = nil
	manifestData, err := json.Marshal(manifestValue)
	if err != nil {
		t.Fatalf("encode old manifest: %v", err)
	}
	archive = rewriteZip(t, archive, map[string][]byte{"manifest.json": manifestData}, nil)

	// Even a currently customized site must return to the built-in heading.
	saveTestStepsCopy(t, env.db, settings.StepsCopyOverrides{
		Title: stepsCopyText("Текущий заголовок"),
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

	restored := readTestStepsCopy(t, env.db)
	if !restored.IsZero() {
		t.Fatalf("old archive left steps copy %#v, want defaults", restored)
	}
}
