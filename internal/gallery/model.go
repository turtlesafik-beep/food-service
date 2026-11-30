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

	KindPhoto = "photo"
	KindVideo = "video"

	// MaxVideos is the total number of videos in the whole gallery.
	MaxVideos = 10

	DirectionUp   = "up"
	DirectionDown = "down"
)

var (
	ErrNotFound           = errors.New("элемент галереи не найден")
	ErrInvalidDescription = errors.New("описание элемента галереи слишком длинное")
	ErrInvalidDirection   = errors.New("неверное направление перемещения")
	ErrVideoLimit         = errors.New("в галерее уже максимум 10 видео")
)

// Photo is one public gallery item. For photographs Filename is the image.
// For videos Filename is the poster and VideoFilename is the original video.
// URL always points to an image, so older clients never fetch a video for a
// gallery card.
type Photo struct {
	ID            int64  `json:"id"`
	Kind          string `json:"kind"`
	Filename      string `json:"filename"`
	VideoFilename string `json:"-"`
	URL           string `json:"url"`
	PosterURL     string `json:"poster_url,omitempty"`
	VideoURL      string `json:"video_url,omitempty"`
	Description   string `json:"description"`
	CreatedAt     string `json:"created_at"`
	SortOrder     int64  `json:"sort_order"`
	// Missing is filled by the admin handler when the database row exists but
	// its file has disappeared. The public gallery never shows such photos.
	Missing bool `json:"missing,omitempty"`
}

// IsVideo reports whether the item has an original video file.
func (p Photo) IsVideo() bool {
	return p.Kind == KindVideo || p.VideoFilename != ""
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
