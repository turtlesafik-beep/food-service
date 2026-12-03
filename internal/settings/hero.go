package settings

import (
	"encoding/json"
	"strings"
)

// The welcome block texts are split into two independent layers:
//
//  1. DefaultHeroCopy is the permanent source of truth. It is compiled into the
//     application and is never read from or written to the database.
//  2. HeroCopyOverrides is the optional administrator layer stored in
//     site_settings.hero_copy_json. Each field is a pointer so the stored state
//     distinguishes "not overridden" (nil) from "explicitly hidden" (pointer to
//     an empty string).
//
// ResolveHeroCopy merges the two layers field by field. A missing override uses
// the original text, while an explicitly empty override hides that element on
// the public page. The original constants are never modified or removed.
//
// Like the administrator-entered values, every built-in default stores the
// Russian text and its Spanish translation in one "Russian | Spanish" string.
// LocalizeHeroCopy splits it for the public endpoint, so a fresh installation is
// already translated without an administrator edit.
const (
	DefaultHeroEyebrow     = "Домашняя кухня · готовим с душой | Cocina casera · hecha con cariño"
	DefaultHeroTitle       = "Вкусная еда, | Comida deliciosa,"
	DefaultHeroTitleAccent = "как дома | como en casa"
	DefaultHeroLead        = "Спокойный домашний вкус, понятный состав и аккуратная подача. " +
		"Выберите блюда, отправьте заказ — а мы соберём для вас точный список продуктов. | " +
		"Un sabor casero y equilibrado, una composición clara y una presentación cuidada. " +
		"Elegí los platos, enviá tu pedido y nosotros prepararemos una lista exacta de productos para vos."
	DefaultHeroPoint1     = "Свежие продукты | Productos frescos"
	DefaultHeroPoint2     = "Понятный состав | Composición clara"
	DefaultHeroPoint3     = "Готовим под заказ | Cocinamos a pedido"
	DefaultHeroBadgeLabel = "Сегодня | Hoy"
	DefaultHeroBadgeText  = "Готовим под заказ | Cocinamos a pedido"

	// MaxHeroCopyFieldLength keeps a single text field reasonably small. The
	// public block is a short welcome section, not a content page.
	MaxHeroCopyFieldLength = 2000
)

// DefaultHeroCopy is the immutable set of original welcome block texts. It
// intentionally duplicates the fallback markup in web/index.html: the HTML
// keeps working without JavaScript, while the Go constants stay the authoritative
// defaults for the API and for the admin reset action. Each value is bilingual,
// matching the stored administrator format.
var DefaultHeroCopy = HeroCopy{
	Eyebrow:     DefaultHeroEyebrow,
	Title:       DefaultHeroTitle,
	TitleAccent: DefaultHeroTitleAccent,
	Lead:        DefaultHeroLead,
	Point1:      DefaultHeroPoint1,
	Point2:      DefaultHeroPoint2,
	Point3:      DefaultHeroPoint3,
	BadgeLabel:  DefaultHeroBadgeLabel,
	BadgeText:   DefaultHeroBadgeText,
}

// HeroCopy is the effective welcome block shown on the public home page. An
// empty field means the administrator explicitly hid that element; the public
// page must not render it.
type HeroCopy struct {
	Eyebrow     string `json:"eyebrow"`
	Title       string `json:"title"`
	TitleAccent string `json:"title_accent"`
	Lead        string `json:"lead"`
	Point1      string `json:"point_1"`
	Point2      string `json:"point_2"`
	Point3      string `json:"point_3"`
	BadgeLabel  string `json:"badge_label"`
	BadgeText   string `json:"badge_text"`
}

// HeroCopyOverrides stores only administrator-defined values. A nil field means
// "use DefaultHeroCopy". A field pointing to an empty string means the
// administrator saved that field empty and intentionally hid the element.
type HeroCopyOverrides struct {
	Eyebrow     *string `json:"eyebrow,omitempty"`
	Title       *string `json:"title,omitempty"`
	TitleAccent *string `json:"title_accent,omitempty"`
	Lead        *string `json:"lead,omitempty"`
	Point1      *string `json:"point_1,omitempty"`
	Point2      *string `json:"point_2,omitempty"`
	Point3      *string `json:"point_3,omitempty"`
	BadgeLabel  *string `json:"badge_label,omitempty"`
	BadgeText   *string `json:"badge_text,omitempty"`
}

// HeroCopyInput is the partial update accepted by the existing settings PUT
// endpoint. Nil fields are not sent and keep their current override.
type HeroCopyInput struct {
	Eyebrow     *string `json:"eyebrow"`
	Title       *string `json:"title"`
	TitleAccent *string `json:"title_accent"`
	Lead        *string `json:"lead"`
	Point1      *string `json:"point_1"`
	Point2      *string `json:"point_2"`
	Point3      *string `json:"point_3"`
	BadgeLabel  *string `json:"badge_label"`
	BadgeText   *string `json:"badge_text"`
}

// ResolveHeroCopy applies stored overrides on top of the protected defaults.
// A nil field keeps the original text; a non-nil field, including one pointing
// to "", replaces it. That lets an explicitly cleared field stay hidden while
// a never-configured installation still shows every original text.
func ResolveHeroCopy(overrides HeroCopyOverrides) HeroCopy {
	value := DefaultHeroCopy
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
	if overrides.Point1 != nil {
		value.Point1 = *overrides.Point1
	}
	if overrides.Point2 != nil {
		value.Point2 = *overrides.Point2
	}
	if overrides.Point3 != nil {
		value.Point3 = *overrides.Point3
	}
	if overrides.BadgeLabel != nil {
		value.BadgeLabel = *overrides.BadgeLabel
	}
	if overrides.BadgeText != nil {
		value.BadgeText = *overrides.BadgeText
	}
	return value
}

// IsZero reports whether no field is overridden.
func (overrides HeroCopyOverrides) IsZero() bool {
	return overrides.Eyebrow == nil &&
		overrides.Title == nil &&
		overrides.TitleAccent == nil &&
		overrides.Lead == nil &&
		overrides.Point1 == nil &&
		overrides.Point2 == nil &&
		overrides.Point3 == nil &&
		overrides.BadgeLabel == nil &&
		overrides.BadgeText == nil
}

// ParseHeroCopyOverrides decodes site_settings.hero_copy_json. Missing,
// malformed or stale data never breaks the public page: it simply means there
// are no overrides and the original texts are used.
func ParseHeroCopyOverrides(raw string) HeroCopyOverrides {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return HeroCopyOverrides{}
	}

	var stored HeroCopyOverrides
	if err := json.Unmarshal([]byte(raw), &stored); err != nil {
		return HeroCopyOverrides{}
	}

	value, err := NormalizeHeroCopyOverrides(stored)
	if err != nil {
		return HeroCopyOverrides{}
	}
	return value
}

// trimHeroCopyField trims accidental whitespace while preserving the presence
// of the override. A nil field stays nil (no override); a field containing only
// spaces becomes a pointer to "" (explicitly hidden).
func trimHeroCopyField(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	return &trimmed
}

// NormalizeHeroCopyOverrides trims accidental whitespace and preserves which
// fields were explicitly submitted. Empty input stays an explicit empty
// override instead of silently falling back to the original text.
func NormalizeHeroCopyOverrides(value HeroCopyOverrides) (HeroCopyOverrides, error) {
	normalized := HeroCopyOverrides{
		Eyebrow:     trimHeroCopyField(value.Eyebrow),
		Title:       trimHeroCopyField(value.Title),
		TitleAccent: trimHeroCopyField(value.TitleAccent),
		Lead:        trimHeroCopyField(value.Lead),
		Point1:      trimHeroCopyField(value.Point1),
		Point2:      trimHeroCopyField(value.Point2),
		Point3:      trimHeroCopyField(value.Point3),
		BadgeLabel:  trimHeroCopyField(value.BadgeLabel),
		BadgeText:   trimHeroCopyField(value.BadgeText),
	}

	for _, field := range []*string{
		normalized.Eyebrow,
		normalized.Title,
		normalized.TitleAccent,
		normalized.Lead,
		normalized.Point1,
		normalized.Point2,
		normalized.Point3,
		normalized.BadgeLabel,
		normalized.BadgeText,
	} {
		if field != nil && len([]rune(*field)) > MaxHeroCopyFieldLength {
			return HeroCopyOverrides{}, ErrHeroTextTooLong
		}
	}

	return normalized, nil
}

func equalHeroCopyField(left, right *string) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}

func equalHeroCopyOverrides(left, right HeroCopyOverrides) bool {
	return equalHeroCopyField(left.Eyebrow, right.Eyebrow) &&
		equalHeroCopyField(left.Title, right.Title) &&
		equalHeroCopyField(left.TitleAccent, right.TitleAccent) &&
		equalHeroCopyField(left.Lead, right.Lead) &&
		equalHeroCopyField(left.Point1, right.Point1) &&
		equalHeroCopyField(left.Point2, right.Point2) &&
		equalHeroCopyField(left.Point3, right.Point3) &&
		equalHeroCopyField(left.BadgeLabel, right.BadgeLabel) &&
		equalHeroCopyField(left.BadgeText, right.BadgeText)
}

// ValidateHeroCopyOverrides checks a value read from a backup archive without
// changing it. Restore rejects malformed manifests before any live data is
// replaced.
func ValidateHeroCopyOverrides(value HeroCopyOverrides) error {
	normalized, err := NormalizeHeroCopyOverrides(value)
	if err != nil {
		return err
	}
	if !equalHeroCopyOverrides(normalized, value) {
		return ErrInvalidHeroCopy
	}
	return nil
}

// MarshalHeroCopyOverrides encodes only overrides for storage and backup. An
// empty set is stored as an empty string, which is the explicit "defaults"
// state. Explicitly hidden fields are encoded as empty strings so they survive
// a database reload and a backup round trip.
func MarshalHeroCopyOverrides(value HeroCopyOverrides) (string, error) {
	normalized, err := NormalizeHeroCopyOverrides(value)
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

func mergeHeroCopyField(current, input *string) *string {
	if input == nil {
		return current
	}
	trimmed := strings.TrimSpace(*input)
	return &trimmed
}

// ApplyHeroCopyInput merges a partial administrator update into the currently
// stored overrides. Omitted fields keep their current override. A submitted
// blank field is stored as an explicit empty override, which hides the element
// until the administrator resets all texts or enters a value again.
func ApplyHeroCopyInput(current HeroCopyOverrides, input HeroCopyInput) (HeroCopyOverrides, error) {
	result := HeroCopyOverrides{
		Eyebrow:     mergeHeroCopyField(current.Eyebrow, input.Eyebrow),
		Title:       mergeHeroCopyField(current.Title, input.Title),
		TitleAccent: mergeHeroCopyField(current.TitleAccent, input.TitleAccent),
		Lead:        mergeHeroCopyField(current.Lead, input.Lead),
		Point1:      mergeHeroCopyField(current.Point1, input.Point1),
		Point2:      mergeHeroCopyField(current.Point2, input.Point2),
		Point3:      mergeHeroCopyField(current.Point3, input.Point3),
		BadgeLabel:  mergeHeroCopyField(current.BadgeLabel, input.BadgeLabel),
		BadgeText:   mergeHeroCopyField(current.BadgeText, input.BadgeText),
	}

	return NormalizeHeroCopyOverrides(result)
}
