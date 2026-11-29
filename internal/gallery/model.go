package gallery

import (
	"errors"
	"strings"
	"unicode/utf8"
)

const (
	// URLPrefix is served by the authenticated storage handler, not by Nginx
	// directly, so generated filenames never reach the filesystem unchecked.
	URLPrefix = "/media/gallery/"

	// MaxDescriptionRunes is a generous caption limit that still keeps the
	// JSON response and the public cards predictable.
	MaxDescriptionRunes = 500

	DirectionUp   = "up"
	DirectionDown = "down"
)

var (
	ErrNotFound           = errors.New("фотография галереи не найдена")
	ErrInvalidDescription = errors.New("описание фотографии слишком длинное")
	ErrInvalidDirection   = errors.New("неверное направление перемещения")
)

// Photo is one public event photo. Filename is the generated name on disk;
// URL is the stable public address used by the gallery page and admin panel.
type Photo struct {
	ID          int64  `json:"id"`
	Filename    string `json:"filename"`
	URL         string `json:"url"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
	SortOrder   int64  `json:"sort_order"`
	// Missing is filled by the admin handler when the database row exists but
	// its file has disappeared. The public gallery never shows such photos.
	Missing bool `json:"missing,omitempty"`
}

// NormalizeDescription trims accidental whitespace and validates the caption.
// An empty result is valid and means "no description".
func NormalizeDescription(value string) (string, error) {
	value = strings.TrimSpace(value)
	if utf8.RuneCountInString(value) > MaxDescriptionRunes {
		return "", ErrInvalidDescription
	}
	return value, nil
}
