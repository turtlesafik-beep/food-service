package backup

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func seedGalleryVideo(t *testing.T, env *testEnv, posterName, videoName, description string) {
	t.Helper()

	if err := os.MkdirAll(env.service.cfg.GalleryDir, 0o755); err != nil {
		t.Fatalf("create gallery dir: %v", err)
	}
	writePhoto(t, env.service.cfg.GalleryDir, posterName, []byte("video-poster"))
	writePhoto(t, env.service.cfg.GalleryDir, videoName, []byte("video-original"))
	if _, err := env.db.Exec(`
		INSERT INTO gallery_photos (kind, filename, video_filename, description, sort_order)
		VALUES ('video', ?, ?, ?, -1)
	`, posterName, videoName, description); err != nil {
		t.Fatalf("insert gallery video: %v", err)
	}
}

func applyArchive(t *testing.T, env *testEnv, archive []byte) restoreSummary {
	t.Helper()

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
		t.Fatalf("apply restore: %v", err)
	}
	return summary
}

func TestBackupAndRestoreIncludesVideoAndPoster(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))
	seedGalleryVideo(t, env, "clip-poster.jpg", "clip.mp4", "Видео банкета")

	archive := buildArchive(t, env.service)

	var archived manifest
	if err := json.Unmarshal(readArchiveEntry(t, archive, "manifest.json"), &archived); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	if archived.Counts["gallery_photos"] != 1 || archived.Counts["gallery_videos"] != 1 {
		t.Fatalf("gallery counts = %#v", archived.Counts)
	}
	if len(archived.Gallery) != 2 {
		t.Fatalf("gallery files in manifest = %d, want poster and video", len(archived.Gallery))
	}
	if data := readArchiveEntry(t, archive, "uploads/gallery/clip.mp4"); string(data) != "video-original" {
		t.Fatalf("video was not archived: %q", data)
	}
	if data := readArchiveEntry(t, archive, "uploads/gallery/clip-poster.jpg"); string(data) != "video-poster" {
		t.Fatalf("poster was not archived: %q", data)
	}

	// Change the live video before restoring the archive.
	if _, err := env.db.Exec(`
		UPDATE gallery_photos SET description = 'Изменено', video_filename = 'other.mp4'
		WHERE filename = 'clip-poster.jpg'
	`); err != nil {
		t.Fatalf("change live video: %v", err)
	}
	writePhoto(t, env.service.cfg.GalleryDir, "other.mp4", []byte("other-video"))

	summary := applyArchive(t, env, archive)
	if summary.GalleryCount != 1 || summary.VideoCount != 1 {
		t.Fatalf("restore summary = gallery %d, video %d", summary.GalleryCount, summary.VideoCount)
	}

	var (
		kind, videoFilename, description string
		sortOrder                        int64
	)
	if err := env.db.QueryRow(`
		SELECT kind, video_filename, description, sort_order
		FROM gallery_photos
		WHERE filename = 'clip-poster.jpg'
	`).Scan(&kind, &videoFilename, &description, &sortOrder); err != nil {
		t.Fatalf("read restored video: %v", err)
	}
	if kind != "video" || videoFilename != "clip.mp4" || description != "Видео банкета" || sortOrder != -1 {
		t.Fatalf("restored video = %q %q %q %d", kind, videoFilename, description, sortOrder)
	}
	for name, want := range map[string]string{
		"clip-poster.jpg": "video-poster",
		"clip.mp4":        "video-original",
	} {
		data, err := os.ReadFile(filepath.Join(env.service.cfg.GalleryDir, name))
		if err != nil || string(data) != want {
			t.Fatalf("restored gallery file %s = %q, %v", name, data, err)
		}
	}
	if _, err := os.Stat(filepath.Join(env.service.cfg.GalleryDir, "other.mp4")); !os.IsNotExist(err) {
		t.Fatalf("video created after archive survived restore")
	}
}

func TestRestoreOldArchiveWithGalleryWithoutVideoColumns(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))
	if err := os.MkdirAll(env.service.cfg.GalleryDir, 0o755); err != nil {
		t.Fatalf("create gallery dir: %v", err)
	}
	writePhoto(t, env.service.cfg.GalleryDir, "old.jpg", []byte("old-photo"))
	if _, err := env.db.Exec(`
		INSERT INTO gallery_photos (filename, description, sort_order)
		VALUES ('old.jpg', 'Старое фото', -1)
	`); err != nil {
		t.Fatalf("insert old gallery photo: %v", err)
	}

	archive := buildArchive(t, env.service)

	oldDBData := readArchiveEntry(t, archive, "database/orders.db")
	oldDBPath := filepath.Join(t.TempDir(), "old-gallery.db")
	if err := os.WriteFile(oldDBPath, oldDBData, 0o600); err != nil {
		t.Fatalf("write old database: %v", err)
	}
	oldDB, err := openSQLite(oldDBPath, true)
	if err != nil {
		t.Fatalf("open old database: %v", err)
	}
	if _, err := oldDB.Exec(`
		CREATE TABLE gallery_photos_legacy (
			id INTEGER PRIMARY KEY,
			filename TEXT NOT NULL UNIQUE,
			description TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			sort_order INTEGER NOT NULL DEFAULT 0
		);
		INSERT INTO gallery_photos_legacy (id, filename, description, created_at, sort_order)
		SELECT id, filename, description, created_at, sort_order FROM gallery_photos;
		DROP TABLE gallery_photos;
		ALTER TABLE gallery_photos_legacy RENAME TO gallery_photos;
	`); err != nil {
		oldDB.Close()
		t.Fatalf("rebuild old gallery schema: %v", err)
	}
	fingerprint, err := schemaFingerprint(context.Background(), oldDB)
	if err != nil {
		oldDB.Close()
		t.Fatalf("fingerprint old gallery schema: %v", err)
	}
	if err := oldDB.Close(); err != nil {
		t.Fatalf("close old database: %v", err)
	}

	oldDBData, err = os.ReadFile(oldDBPath)
	if err != nil {
		t.Fatalf("read old database: %v", err)
	}
	oldDBInfo, err := fileInfo(oldDBPath)
	if err != nil {
		t.Fatalf("stat old database: %v", err)
	}
	var manifestValue manifest
	if err := json.Unmarshal(readArchiveEntry(t, archive, "manifest.json"), &manifestValue); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	manifestValue.SchemaFingerprint = fingerprint
	manifestValue.Database.Size = oldDBInfo.Size()
	manifestValue.Database.SHA256 = oldDBInfo.hash
	delete(manifestValue.Counts, "gallery_videos")
	manifestData, err := json.Marshal(manifestValue)
	if err != nil {
		t.Fatalf("encode old manifest: %v", err)
	}
	archive = rewriteZip(t, archive, map[string][]byte{
		"manifest.json":      manifestData,
		"database/orders.db": oldDBData,
	}, nil)

	applyArchive(t, env, archive)

	var kind, videoFilename, description string
	if err := env.db.QueryRow(`
		SELECT kind, video_filename, description
		FROM gallery_photos
		WHERE filename = 'old.jpg'
	`).Scan(&kind, &videoFilename, &description); err != nil {
		t.Fatalf("read restored old photo: %v", err)
	}
	if kind != "photo" || videoFilename != "" || description != "Старое фото" {
		t.Fatalf("restored old row = %q %q %q", kind, videoFilename, description)
	}
}

func TestBackupSizeIsCheckedBeforeHeaders(t *testing.T) {
	env := newTestEnv(t, 1024)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	summary, err := env.service.PrepareBackup()
	if err != nil {
		t.Fatalf("prepare backup: %v", err)
	}
	var buffer bytes.Buffer
	err = env.service.WriteArchive(context.Background(), summary.ID, &buffer)
	if !errors.Is(err, ErrArchiveTooBig) {
		t.Fatalf("expected ErrArchiveTooBig, got %v", err)
	}
	if buffer.Len() != 0 {
		t.Fatalf("partial archive was written to the client: %d bytes", buffer.Len())
	}
}

func TestEnsureFreeSpaceRejectsImpossibleRequest(t *testing.T) {
	err := ensureFreeSpace(t.TempDir(), int64(1)<<62)
	if !errors.Is(err, ErrNoDiskSpace) {
		t.Fatalf("expected ErrNoDiskSpace, got %v", err)
	}
}
