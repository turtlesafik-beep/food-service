package settings

import (
	"encoding/json"
	"strings"
)

// The heading of the "how it works" block follows the same two-layer model as
// the welcome block, the gallery title block and the coverage page heading:
//
//  1. DefaultStepsCopy is the permanent source of truth. It is compiled into
//     the application and is never read from or written to the database.
//  2. StepsCopyOverrides is the optional administrator layer stored in
//     site_settings.steps_copy_json. Each field is a pointer so the stored
//     state distinguishes "not overridden" (nil) from "explicitly hidden"
//     (pointer to an empty string).
//
// ResolveStepsCopy merges the two layers field by field. A missing override
// uses the original text, while an explicitly empty override hides that element
// on the public home page. The original constants are never modified.
//
// The built-in defaults and the administrator values use the same
// "Russian | Spanish" format as the step cards, so one localization path keeps
// the whole block translated.
const (
	DefaultStepsCopyEyebrow = "Как это работает | Cómo funciona"
	DefaultStepsCopyTitle   = "Три спокойных шага | Tres pasos sencillos"

	// MaxStepsCopyFieldLength keeps one heading field reasonably small. The
	// section heading is a short label, not a content page.
	MaxStepsCopyFieldLength = 2000
)

// DefaultStepsCopy is the immutable set of original section heading texts. It
// intentionally duplicates the fallback markup in web/index.html: the HTML
// keeps working without JavaScript, while the Go constants stay the
// authoritative defaults for the API and for the admin reset action.
var DefaultStepsCopy = StepsCopy{
	Eyebrow: DefaultStepsCopyEyebrow,
	Title:   DefaultStepsCopyTitle,
}

// StepsCopy is the effective heading shown above the public step cards. An
// empty field means the administrator explicitly hid that element; the public
// page must not render it.
type StepsCopy struct {
	Eyebrow string `json:"eyebrow"`
	Title   string `json:"title"`
}

// StepsCopyOverrides stores only administrator-defined values. A nil field
// means "use DefaultStepsCopy". A field pointing to an empty string means the
// administrator saved that field empty and intentionally hid the element.
type StepsCopyOverrides struct {
	Eyebrow *string `json:"eyebrow,omitempty"`
	Title   *string `json:"title,omitempty"`
}

// StepsCopyInput is the partial update accepted by the existing settings PUT
// endpoint. Nil fields are not sent and keep their current override.
type StepsCopyInput struct {
	Eyebrow *string `json:"eyebrow"`
	Title   *string `json:"title"`
}

// ResolveStepsCopy applies stored overrides on top of the protected defaults.
// A nil field keeps the original text; a non-nil field, including one pointing
// to "", replaces it. That lets an explicitly cleared field stay hidden while a
// never-configured installation still shows every original text.
func ResolveStepsCopy(overrides StepsCopyOverrides) StepsCopy {
	value := DefaultStepsCopy
	if overrides.Eyebrow != nil {
		value.Eyebrow = *overrides.Eyebrow
	}
	if overrides.Title != nil {
		value.Title = *overrides.Title
	}
	return value
}

// IsZero reports whether no field is overridden.
func (overrides StepsCopyOverrides) IsZero() bool {
	return overrides.Eyebrow == nil && overrides.Title == nil
}

// ParseStepsCopyOverrides decodes site_settings.steps_copy_json. Missing,
// malformed or stale data never breaks the public page: it simply means there
// are no overrides and the original texts are used.
func ParseStepsCopyOverrides(raw string) StepsCopyOverrides {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return StepsCopyOverrides{}
	}

	var stored StepsCopyOverrides
	if err := json.Unmarshal([]byte(raw), &stored); err != nil {
		return StepsCopyOverrides{}
	}

	value, err := NormalizeStepsCopyOverrides(stored)
	if err != nil {
		return StepsCopyOverrides{}
	}
	return value
}

// trimStepsCopyField trims accidental whitespace while preserving the presence
// of the override. A nil field stays nil (no override); a field containing only
// spaces becomes a pointer to "" (explicitly hidden).
func trimStepsCopyField(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	return &trimmed
}

// NormalizeStepsCopyOverrides trims accidental whitespace and preserves which
// fields were explicitly submitted. Empty input stays an explicit empty
// override instead of silently falling back to the original text.
func NormalizeStepsCopyOverrides(value StepsCopyOverrides) (StepsCopyOverrides, error) {
	normalized := StepsCopyOverrides{
		Eyebrow: trimStepsCopyField(value.Eyebrow),
		Title:   trimStepsCopyField(value.Title),
	}

	for _, field := range []*string{normalized.Eyebrow, normalized.Title} {
		if field != nil && len([]rune(*field)) > MaxStepsCopyFieldLength {
			return StepsCopyOverrides{}, ErrStepsCopyTextTooLong
		}
	}

	return normalized, nil
}

func equalStepsCopyField(left, right *string) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}

func equalStepsCopyOverrides(left, right StepsCopyOverrides) bool {
	return equalStepsCopyField(left.Eyebrow, right.Eyebrow) &&
		equalStepsCopyField(left.Title, right.Title)
}

// ValidateStepsCopyOverrides checks a value read from a backup archive without
// changing it. Restore rejects malformed manifests before any live data is
// replaced.
func ValidateStepsCopyOverrides(value StepsCopyOverrides) error {
	normalized, err := NormalizeStepsCopyOverrides(value)
	if err != nil {
		return err
	}
	if !equalStepsCopyOverrides(normalized, value) {
		return ErrInvalidStepsCopy
	}
	return nil
}

// MarshalStepsCopyOverrides encodes only overrides for storage and backup. An
// empty set is stored as an empty string, which is the explicit "defaults"
// state. Explicitly hidden fields are encoded as empty strings so they survive
// a database reload and a backup round trip.
func MarshalStepsCopyOverrides(value StepsCopyOverrides) (string, error) {
	normalized, err := NormalizeStepsCopyOverrides(value)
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

func mergeStepsCopyField(current, input *string) *string {
	if input == nil {
		return current
	}
	trimmed := strings.TrimSpace(*input)
	return &trimmed
}

// ApplyStepsCopyInput merges a partial administrator update into the currently
// stored overrides. Omitted fields keep their current override. A submitted
// blank field is stored as an explicit empty override, which hides the element
// until the administrator resets all texts or enters a value again.
func ApplyStepsCopyInput(current StepsCopyOverrides, input StepsCopyInput) (StepsCopyOverrides, error) {
	result := StepsCopyOverrides{
		Eyebrow: mergeStepsCopyField(current.Eyebrow, input.Eyebrow),
		Title:   mergeStepsCopyField(current.Title, input.Title),
	}

	return NormalizeStepsCopyOverrides(result)
}
