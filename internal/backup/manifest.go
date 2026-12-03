package backup

import (
	"time"

	"food-service/internal/settings"
)

type manifest struct {
	Format            string           `json:"format"`
	FormatVersion     int              `json:"format_version"`
	CreatedAt         time.Time        `json:"created_at"`
	AppVersion        string           `json:"app_version"`
	SchemaVersion     int              `json:"schema_version"`
	SchemaFingerprint string           `json:"schema_fingerprint"`
	Database          databaseInfo     `json:"database"`
	Counts            map[string]int64 `json:"counts"`
	Photos            []photoInfo      `json:"photos"`
	// Gallery lists event gallery files archived under uploads/gallery. It is
	// omitted for archives created before the gallery existed, which restores
	// as an empty gallery.
	Gallery  []photoInfo   `json:"gallery,omitempty"`
	Branding *brandingInfo `json:"branding,omitempty"`
	// Contacts carries the public contact list, which lives in site_settings.
	// site_settings is not copied as a table, so the list travels with the
	// manifest like branding. A nil value means the archive predates contacts;
	// such an archive keeps the contacts already configured in the live site.
	// A non-nil empty list is a real "no contacts" state and clears them.
	Contacts []settings.Contact `json:"contacts"`
	// HeroCopy carries only administrator overrides of the welcome block.
	// Original texts are code constants in settings.DefaultHeroCopy and never
	// travel in the archive. Explicitly empty fields are archived as empty
	// strings so hidden elements stay hidden. A nil value (including archives
	// created before this field existed) restores the code defaults.
	HeroCopy *settings.HeroCopyOverrides `json:"hero_copy,omitempty"`
	// GalleryCopy carries only administrator overrides of the public gallery
	// title block. Original texts are code constants in
	// settings.DefaultGalleryCopy and never travel in the archive. Explicitly
	// empty fields are archived as empty strings so hidden elements stay hidden.
	// A nil value (including archives created before this field existed)
	// restores the code defaults.
	GalleryCopy *settings.GalleryCopyOverrides `json:"gallery_copy,omitempty"`
	// CoverageCopy carries only administrator overrides of the public coverage
	// page heading block. Original texts are code constants in
	// settings.DefaultCoverageCopy and never travel in the archive. Explicitly
	// empty fields are archived as empty strings so hidden elements stay hidden.
	// A nil value (including archives created before this field existed)
	// restores the code defaults.
	CoverageCopy *settings.CoverageCopyOverrides `json:"coverage_copy,omitempty"`
}

// brandingInfo carries the site logo and home page photo settings with their
// file associations. The image files themselves are archived with the other
// uploads, so a restore can rebuild the complete state. Older archives have no
// branding object or no hero_photo_url; both are treated as "not configured",
// which keeps the logo emoji and the original hero illustration fallbacks.
type brandingInfo struct {
	LogoURL      string `json:"logo_url,omitempty"`
	ShowLogo     bool   `json:"show_logo"`
	HeroPhotoURL string `json:"hero_photo_url,omitempty"`
}

type databaseInfo struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

type photoInfo struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

type backupSummary struct {
	ID            string           `json:"id"`
	CreatedAt     time.Time        `json:"created_at"`
	ExpiresAt     time.Time        `json:"expires_at"`
	DownloadedAt  time.Time        `json:"downloaded_at,omitempty"`
	ConfirmedAt   time.Time        `json:"confirmed_at,omitempty"`
	Size          int64            `json:"size,omitempty"`
	SHA256        string           `json:"sha256,omitempty"`
	SchemaVersion int              `json:"schema_version,omitempty"`
	Counts        map[string]int64 `json:"counts,omitempty"`
	PhotoCount    int              `json:"photo_count,omitempty"`
	GalleryCount  int              `json:"gallery_count,omitempty"`
	VideoCount    int              `json:"video_count,omitempty"`
}

type restoreSummary struct {
	ID            string           `json:"restore_id"`
	CreatedAt     time.Time        `json:"created_at"`
	ExpiresAt     time.Time        `json:"expires_at"`
	ArchiveSize   int64            `json:"archive_size"`
	DatabaseSize  int64            `json:"database_size"`
	SchemaVersion int              `json:"schema_version"`
	Counts        map[string]int64 `json:"counts"`
	PhotoCount    int              `json:"photo_count"`
	GalleryCount  int              `json:"gallery_count"`
	VideoCount    int              `json:"video_count"`
}

type applyRequest struct {
	Confirmation   string `json:"confirmation"`
	SafetyBackupID string `json:"safety_backup_id"`
}
