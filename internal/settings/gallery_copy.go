package settings

import (
	"encoding/json"
	"strings"
)

// The gallery title block follows the same two-layer model as the welcome
// block on the public home page:
//
//  1. DefaultGalleryCopy is the permanent source of truth. It is compiled into
//     the application and is never read from or written to the database.
//  2. GalleryCopyOverrides is the optional administrator layer stored in
//     site_settings.gallery_copy_json. Each field is a pointer so the stored
//     state distinguishes "not overridden" (nil) from "explicitly hidden"
//     (pointer to an empty string).
//
// ResolveGalleryCopy merges the two layers field by field. A missing override
// uses the original text, while an explicitly empty override hides that element
// on the public gallery page. The original constants are never modified.
//
// Like the administrator-entered values, every built-in default stores the
// Russian text and its Spanish translation in one "Russian | Spanish" string.
// LocalizeGalleryCopy splits it for the public endpoint, so a fresh installation
// is already translated without an administrator edit.
const (
	DefaultGalleryEyebrow     = "Наши мероприятия | Nuestros eventos"
	DefaultGalleryTitle       = "Вкусные | Deliciosos"
	DefaultGalleryTitleAccent = "воспоминания | recuerdos"
	DefaultGalleryLead        = "Свадьбы, дни рождения и юбилеи, для которых мы готовили и накрывали столы. " +
		"Нажмите на фотографию, чтобы рассмотреть её крупнее. | " +
		"Bodas, cumpleaños y aniversarios para los que preparamos la comida y montamos las mesas. " +
		"Elige una fotografía para verla más de cerca."

	// MaxGalleryCopyFieldLength keeps a single text field reasonably small. The
	// gallery heading is a short title block, not a content page.
	MaxGalleryCopyFieldLength = 2000
)

// DefaultGalleryCopy is the immutable set of original gallery title texts. It
// intentionally duplicates the fallback markup in web/gallery.html: the HTML
// keeps working without JavaScript, while the Go constants stay the
// authoritative defaults for the API and for the admin reset action. Each value
// is bilingual, matching the stored administrator format.
var DefaultGalleryCopy = GalleryCopy{
	Eyebrow:     DefaultGalleryEyebrow,
	Title:       DefaultGalleryTitle,
	TitleAccent: DefaultGalleryTitleAccent,
	Lead:        DefaultGalleryLead,
}

// GalleryCopy is the effective gallery title block shown on the public page.
// An empty field means the administrator explicitly hid that element; the
// public page must not render it.
type GalleryCopy struct {
	Eyebrow     string `json:"eyebrow"`
	Title       string `json:"title"`
	TitleAccent string `json:"title_accent"`
	Lead        string `json:"lead"`
}

// GalleryCopyOverrides stores only administrator-defined values. A nil field
// means "use DefaultGalleryCopy". A field pointing to an empty string means the
// administrator saved that field empty and intentionally hid the element.
type GalleryCopyOverrides struct {
	Eyebrow     *string `json:"eyebrow,omitempty"`
	Title       *string `json:"title,omitempty"`
	TitleAccent *string `json:"title_accent,omitempty"`
	Lead        *string `json:"lead,omitempty"`
}

// GalleryCopyInput is the partial update accepted by the existing settings PUT
// endpoint. Nil fields are not sent and keep their current override.
type GalleryCopyInput struct {
	Eyebrow     *string `json:"eyebrow"`
	Title       *string `json:"title"`
	TitleAccent *string `json:"title_accent"`
	Lead        *string `json:"lead"`
}

// ResolveGalleryCopy applies stored overrides on top of the protected defaults.
// A nil field keeps the original text; a non-nil field, including one pointing
// to "", replaces it. That lets an explicitly cleared field stay hidden while a
// never-configured installation still shows every original text.
func ResolveGalleryCopy(overrides GalleryCopyOverrides) GalleryCopy {
	value := DefaultGalleryCopy
	if overrides.Eyebrow != nil {
		value.Eyebrow = *overrides.Eyebrow
	}
	if overrides.Title != nil {
		value.Title = *overrides.Title
	}
	if overrides.TitleAccent != nil {
		value.TitleAccent = *overrides.TitleAccent
	}
	if overrides.Lead != nil {
		value.Lead = *overrides.Lead
	}
	return value
}

// IsZero reports whether no field is overridden.
func (overrides GalleryCopyOverrides) IsZero() bool {
	return overrides.Eyebrow == nil &&
		overrides.Title == nil &&
		overrides.TitleAccent == nil &&
		overrides.Lead == nil
}

// ParseGalleryCopyOverrides decodes site_settings.gallery_copy_json. Missing,
// malformed or stale data never breaks the public page: it simply means there
// are no overrides and the original texts are used.
func ParseGalleryCopyOverrides(raw string) GalleryCopyOverrides {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return GalleryCopyOverrides{}
	}

	var stored GalleryCopyOverrides
	if err := json.Unmarshal([]byte(raw), &stored); err != nil {
		return GalleryCopyOverrides{}
	}

	value, err := NormalizeGalleryCopyOverrides(stored)
	if err != nil {
		return GalleryCopyOverrides{}
	}
	return value
}

// trimGalleryCopyField trims accidental whitespace while preserving the presence
// of the override. A nil field stays nil (no override); a field containing only
// spaces becomes a pointer to "" (explicitly hidden).
func trimGalleryCopyField(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	return &trimmed
}

// NormalizeGalleryCopyOverrides trims accidental whitespace and preserves which
// fields were explicitly submitted. Empty input stays an explicit empty
// override instead of silently falling back to the original text.
func NormalizeGalleryCopyOverrides(value GalleryCopyOverrides) (GalleryCopyOverrides, error) {
	normalized := GalleryCopyOverrides{
		Eyebrow:     trimGalleryCopyField(value.Eyebrow),
		Title:       trimGalleryCopyField(value.Title),
		TitleAccent: trimGalleryCopyField(value.TitleAccent),
		Lead:        trimGalleryCopyField(value.Lead),
	}

	for _, field := range []*string{
		normalized.Eyebrow,
		normalized.Title,
		normalized.TitleAccent,
		normalized.Lead,
	} {
		if field != nil && len([]rune(*field)) > MaxGalleryCopyFieldLength {
			return GalleryCopyOverrides{}, ErrGalleryTextTooLong
		}
	}

	return normalized, nil
}

func equalGalleryCopyField(left, right *string) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}

func equalGalleryCopyOverrides(left, right GalleryCopyOverrides) bool {
	return equalGalleryCopyField(left.Eyebrow, right.Eyebrow) &&
		equalGalleryCopyField(left.Title, right.Title) &&
		equalGalleryCopyField(left.TitleAccent, right.TitleAccent) &&
		equalGalleryCopyField(left.Lead, right.Lead)
}

// ValidateGalleryCopyOverrides checks a value read from a backup archive without
// changing it. Restore rejects malformed manifests before any live data is
// replaced.
func ValidateGalleryCopyOverrides(value GalleryCopyOverrides) error {
	normalized, err := NormalizeGalleryCopyOverrides(value)
	if err != nil {
		return err
	}
	if !equalGalleryCopyOverrides(normalized, value) {
		return ErrInvalidGalleryCopy
	}
	return nil
}

// MarshalGalleryCopyOverrides encodes only overrides for storage and backup. An
// empty set is stored as an empty string, which is the explicit "defaults"
// state. Explicitly hidden fields are encoded as empty strings so they survive a
// database reload and a backup round trip.
func MarshalGalleryCopyOverrides(value GalleryCopyOverrides) (string, error) {
	normalized, err := NormalizeGalleryCopyOverrides(value)
	if err != nil {
		return "", err
	}
	if normalized.IsZero() {
		return "", nil
	}

	data, err := json.Marshal(normalized)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func mergeGalleryCopyField(current, input *string) *string {
	if input == nil {
		return current
	}
	trimmed := strings.TrimSpace(*input)
	return &trimmed
}

// ApplyGalleryCopyInput merges a partial administrator update into the currently
// stored overrides. Omitted fields keep their current override. A submitted
// blank field is stored as an explicit empty override, which hides the element
// until the administrator resets all texts or enters a value again.
func ApplyGalleryCopyInput(current GalleryCopyOverrides, input GalleryCopyInput) (GalleryCopyOverrides, error) {
	result := GalleryCopyOverrides{
		Eyebrow:     mergeGalleryCopyField(current.Eyebrow, input.Eyebrow),
		Title:       mergeGalleryCopyField(current.Title, input.Title),
		TitleAccent: mergeGalleryCopyField(current.TitleAccent, input.TitleAccent),
		Lead:        mergeGalleryCopyField(current.Lead, input.Lead),
	}

	return NormalizeGalleryCopyOverrides(result)
}
