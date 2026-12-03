package settings

import (
	"encoding/json"
	"strings"
)

// The public coverage page heading follows the same two-layer model as the
// welcome block on the home page and the gallery title block:
//
//  1. DefaultCoverageCopy is the permanent source of truth. It is compiled into
//     the application and is never read from or written to the database.
//  2. CoverageCopyOverrides is the optional administrator layer stored in
//     site_settings.coverage_copy_json. Each field is a pointer so the stored
//     state distinguishes "not overridden" (nil) from "explicitly hidden"
//     (pointer to an empty string).
//
// ResolveCoverageCopy merges the two layers field by field. A missing override
// uses the original text, while an explicitly empty override hides that element
// on the public coverage page. The original constants are never modified.
//
// Every built-in default stores the Russian text and its Spanish translation in
// one "Russian | Spanish" string. LocalizeCoverageCopy splits it for the public
// endpoint, so a fresh installation is already translated without an
// administrator edit.
const (
	DefaultCoverageEyebrow = "Зоны работы | Zonas de cobertura"
	DefaultCoverageTitle   = "Мы работаем в этих районах | Trabajamos en estas zonas"
	DefaultCoverageLead    = "Готовим и доставляем домашнюю кухню в выбранные районы Буэнос-Айреса. " +
		"Проверьте свой район в списке — карта показывает те же зоны. | " +
		"Cocinamos y entregamos comida casera en barrios seleccionados de Buenos Aires. " +
		"Buscá tu barrio en la lista: el mapa muestra las mismas zonas."
	DefaultCoverageOutsideNote = "Выезд за пределы зоны обслуживания возможен по предварительному " +
		"согласованию — напишите или позвоните нам. | " +
		"Las entregas fuera de la zona de cobertura se coordinan previamente: " +
		"escribinos o llamanos."

	// MaxCoverageCopyFieldLength keeps a single text field reasonably small. The
	// coverage heading is a short intro block, not a content page.
	MaxCoverageCopyFieldLength = 2000
)

// DefaultCoverageCopy is the immutable set of original coverage page texts. It
// intentionally duplicates the fallback markup in web/coverage.html: the HTML
// keeps working without JavaScript, while the Go constants stay the
// authoritative defaults for the API and for the admin reset action. Each value
// is bilingual, matching the stored administrator format.
var DefaultCoverageCopy = CoverageCopy{
	Eyebrow:     DefaultCoverageEyebrow,
	Title:       DefaultCoverageTitle,
	Lead:        DefaultCoverageLead,
	OutsideNote: DefaultCoverageOutsideNote,
}

// CoverageCopy is the effective heading block shown on the public coverage
// page. An empty field means the administrator explicitly hid that element; the
// public page must not render it.
type CoverageCopy struct {
	Eyebrow     string `json:"eyebrow"`
	Title       string `json:"title"`
	Lead        string `json:"lead"`
	OutsideNote string `json:"outside_note"`
}

// CoverageCopyOverrides stores only administrator-defined values. A nil field
// means "use DefaultCoverageCopy". A field pointing to an empty string means the
// administrator saved that field empty and intentionally hid the element.
type CoverageCopyOverrides struct {
	Eyebrow     *string `json:"eyebrow,omitempty"`
	Title       *string `json:"title,omitempty"`
	Lead        *string `json:"lead,omitempty"`
	OutsideNote *string `json:"outside_note,omitempty"`
}

// CoverageCopyInput is the partial update accepted by the existing settings PUT
// endpoint. Nil fields are not sent and keep their current override.
type CoverageCopyInput struct {
	Eyebrow     *string `json:"eyebrow"`
	Title       *string `json:"title"`
	Lead        *string `json:"lead"`
	OutsideNote *string `json:"outside_note"`
}

// ResolveCoverageCopy applies stored overrides on top of the protected
// defaults. A nil field keeps the original text; a non-nil field, including one
// pointing to "", replaces it. That lets an explicitly cleared field stay hidden
// while a never-configured installation still shows every original text.
func ResolveCoverageCopy(overrides CoverageCopyOverrides) CoverageCopy {
	value := DefaultCoverageCopy
	if overrides.Eyebrow != nil {
		value.Eyebrow = *overrides.Eyebrow
	}
	if overrides.Title != nil {
		value.Title = *overrides.Title
	}
	if overrides.Lead != nil {
		value.Lead = *overrides.Lead
	}
	if overrides.OutsideNote != nil {
		value.OutsideNote = *overrides.OutsideNote
	}
	return value
}

// IsZero reports whether no field is overridden.
func (overrides CoverageCopyOverrides) IsZero() bool {
	return overrides.Eyebrow == nil &&
		overrides.Title == nil &&
		overrides.Lead == nil &&
		overrides.OutsideNote == nil
}

// ParseCoverageCopyOverrides decodes site_settings.coverage_copy_json. Missing,
// malformed or stale data never breaks the public page: it simply means there
// are no overrides and the original texts are used.
func ParseCoverageCopyOverrides(raw string) CoverageCopyOverrides {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return CoverageCopyOverrides{}
	}

	var stored CoverageCopyOverrides
	if err := json.Unmarshal([]byte(raw), &stored); err != nil {
		return CoverageCopyOverrides{}
	}

	value, err := NormalizeCoverageCopyOverrides(stored)
	if err != nil {
		return CoverageCopyOverrides{}
	}
	return value
}

// trimCoverageCopyField trims accidental whitespace while preserving the
// presence of the override. A nil field stays nil (no override); a field
// containing only spaces becomes a pointer to "" (explicitly hidden).
func trimCoverageCopyField(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	return &trimmed
}

// NormalizeCoverageCopyOverrides trims accidental whitespace and preserves
// which fields were explicitly submitted. Empty input stays an explicit empty
// override instead of silently falling back to the original text.
func NormalizeCoverageCopyOverrides(value CoverageCopyOverrides) (CoverageCopyOverrides, error) {
	normalized := CoverageCopyOverrides{
		Eyebrow:     trimCoverageCopyField(value.Eyebrow),
		Title:       trimCoverageCopyField(value.Title),
		Lead:        trimCoverageCopyField(value.Lead),
		OutsideNote: trimCoverageCopyField(value.OutsideNote),
	}

	for _, field := range []*string{
		normalized.Eyebrow,
		normalized.Title,
		normalized.Lead,
		normalized.OutsideNote,
	} {
		if field != nil && len([]rune(*field)) > MaxCoverageCopyFieldLength {
			return CoverageCopyOverrides{}, ErrCoverageTextTooLong
		}
	}

	return normalized, nil
}

func equalCoverageCopyField(left, right *string) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}

func equalCoverageCopyOverrides(left, right CoverageCopyOverrides) bool {
	return equalCoverageCopyField(left.Eyebrow, right.Eyebrow) &&
		equalCoverageCopyField(left.Title, right.Title) &&
		equalCoverageCopyField(left.Lead, right.Lead) &&
		equalCoverageCopyField(left.OutsideNote, right.OutsideNote)
}

// ValidateCoverageCopyOverrides checks a value read from a backup archive
// without changing it. Restore rejects malformed manifests before any live
// data is replaced.
func ValidateCoverageCopyOverrides(value CoverageCopyOverrides) error {
	normalized, err := NormalizeCoverageCopyOverrides(value)
	if err != nil {
		return err
	}
	if !equalCoverageCopyOverrides(normalized, value) {
		return ErrInvalidCoverageCopy
	}
	return nil
}

// MarshalCoverageCopyOverrides encodes only overrides for storage and backup.
// An empty set is stored as an empty string, which is the explicit "defaults"
// state. Explicitly hidden fields are encoded as empty strings so they survive
// a database reload and a backup round trip.
func MarshalCoverageCopyOverrides(value CoverageCopyOverrides) (string, error) {
	normalized, err := NormalizeCoverageCopyOverrides(value)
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

func mergeCoverageCopyField(current, input *string) *string {
	if input == nil {
		return current
	}
	trimmed := strings.TrimSpace(*input)
	return &trimmed
}

// ApplyCoverageCopyInput merges a partial administrator update into the
// currently stored overrides. Omitted fields keep their current override. A
// submitted blank field is stored as an explicit empty override, which hides
// the element until the administrator resets all texts or enters a value again.
func ApplyCoverageCopyInput(current CoverageCopyOverrides, input CoverageCopyInput) (CoverageCopyOverrides, error) {
	result := CoverageCopyOverrides{
		Eyebrow:     mergeCoverageCopyField(current.Eyebrow, input.Eyebrow),
		Title:       mergeCoverageCopyField(current.Title, input.Title),
		Lead:        mergeCoverageCopyField(current.Lead, input.Lead),
		OutsideNote: mergeCoverageCopyField(current.OutsideNote, input.OutsideNote),
	}

	return NormalizeCoverageCopyOverrides(result)
}
