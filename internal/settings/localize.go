package settings

import (
	"net/http"
	"strings"
)

// Public site languages. The welcome block and the menu filter names are
// localized; every other section and the whole admin panel stay Russian.
const (
	LanguageRU = "ru"
	LanguageES = "es"
)

// heroCopySpanish contains the Spanish originals of DefaultHeroCopy. They are
// code constants like the Russian originals, so no database column, migration
// or admin field is needed. A custom administrator text without a "|"
// separator is shown unchanged on both languages.
var heroCopySpanish = HeroCopy{
	Eyebrow:     "Cocina casera · hecha con cariño",
	Title:       "Comida deliciosa,",
	TitleAccent: "como en casa",
	Lead: "Un sabor casero y equilibrado, una composición clara y una presentación cuidada. " +
		"Elegí los platos, enviá tu pedido y nosotros prepararemos una lista exacta de productos para vos.",
	Point1:     "Productos frescos",
	Point2:     "Composición clara",
	Point3:     "Cocinamos a pedido",
	BadgeLabel: "Hoy",
	BadgeText:  "Cocinamos a pedido",
}

// NormalizeLanguage maps any language tag to a supported public language. Only
// Spanish is recognized as a translation; everything else opens the Russian
// site, matching the requested fallback rule.
func NormalizeLanguage(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if index := strings.IndexAny(value, "-_"); index >= 0 {
		value = value[:index]
	}
	if value == LanguageES {
		return LanguageES
	}
	return LanguageRU
}

// RequestLanguage resolves the language of a public API request. An explicit
// "lang" query parameter is authoritative because the storefront stores the
// visitor's manual choice in localStorage and sends it with the request. When
// the parameter is absent, the browser's primary Accept-Language entry is used
// so a first visit opens in Spanish for Spanish browsers and in Russian for
// every other language.
func RequestLanguage(r *http.Request) string {
	if r == nil {
		return LanguageRU
	}

	if raw := strings.TrimSpace(r.URL.Query().Get("lang")); raw != "" {
		return NormalizeLanguage(raw)
	}

	return languageFromAcceptLanguage(r.Header.Get("Accept-Language"))
}

func languageFromAcceptLanguage(header string) string {
	primary := strings.TrimSpace(strings.SplitN(header, ",", 2)[0])
	if index := strings.IndexByte(primary, ';'); index >= 0 {
		primary = strings.TrimSpace(primary[:index])
	}
	if primary == "" {
		return LanguageRU
	}
	return NormalizeLanguage(primary)
}

// splitBilingualText divides a stored "Russian | Spanish" value at the first
// "|" only. Any further "|" characters stay in the Spanish part and never
// break parsing.
func splitBilingualText(value string) (russian, spanish string, hasSeparator bool) {
	index := strings.IndexByte(value, '|')
	if index < 0 {
		return value, "", false
	}
	return strings.TrimSpace(value[:index]), strings.TrimSpace(value[index+1:]), true
}

// LocalizeText returns the public display value of a "Russian | Spanish"
// field. It is the single shared primitive for every localized public text:
//
//   - Russian: the left part before "|", or the whole value when there is no
//     separator.
//   - Spanish: the right part when it is filled, otherwise the Russian
//     original (left part or whole value).
//
// The stored value is never modified; only the response shown on the public
// site is localized.
func LocalizeText(value, language string) string {
	russian, spanish, hasSeparator := splitBilingualText(value)

	if NormalizeLanguage(language) == LanguageES && hasSeparator && spanish != "" {
		return spanish
	}

	return russian
}

// localizeHeroField returns the display value for one welcome block field.
// LocalizeText handles the stored "Russian | Spanish" strings; built-in
// defaults that have no separator additionally use their Spanish counterpart,
// so a fresh installation is translated without an administrator edit.
//
// An explicitly empty field stays empty on both languages, which preserves the
// existing "hide this element" behaviour.
func localizeHeroField(value, language, russianDefault, spanishDefault string) string {
	language = NormalizeLanguage(language)

	if _, _, hasSeparator := splitBilingualText(value); !hasSeparator &&
		language == LanguageES && value != "" && value == russianDefault {
		return spanishDefault
	}

	return LocalizeText(value, language)
}

// LocalizeGalleryCopy produces the public gallery title block for the requested
// language. The built-in defaults and the administrator overrides both use the
// same "Russian | Spanish" format, so the shared LocalizeText primitive handles
// every field. The stored settings are never modified.
func LocalizeGalleryCopy(value GalleryCopy, language string) GalleryCopy {
	return GalleryCopy{
		Eyebrow:     LocalizeText(value.Eyebrow, language),
		Title:       LocalizeText(value.Title, language),
		TitleAccent: LocalizeText(value.TitleAccent, language),
		Lead:        LocalizeText(value.Lead, language),
	}
}

// LocalizeCoverageCopy produces the public coverage page heading for the
// requested language. The built-in defaults and the administrator overrides
// both use the same "Russian | Spanish" format, so the shared LocalizeText
// primitive handles every field. The stored settings are never modified.
func LocalizeCoverageCopy(value CoverageCopy, language string) CoverageCopy {
	return CoverageCopy{
		Eyebrow:     LocalizeText(value.Eyebrow, language),
		Title:       LocalizeText(value.Title, language),
		Lead:        LocalizeText(value.Lead, language),
		OutsideNote: LocalizeText(value.OutsideNote, language),
	}
}

// LocalizeStepsCopy produces the public heading of the "how it works" block
// for the requested language. It uses the same fallback rule as the step cards:
// a missing translation shows the other language instead of an empty element.
func LocalizeStepsCopy(value StepsCopy, language string) StepsCopy {
	return StepsCopy{
		Eyebrow: localizeStepText(value.Eyebrow, language),
		Title:   localizeStepText(value.Title, language),
	}
}

// LocalizeHeroCopy produces the public welcome block for the requested
// language. The stored settings are never modified: this only builds the
// response body of the public settings endpoint.
func LocalizeHeroCopy(value HeroCopy, language string) HeroCopy {
	language = NormalizeLanguage(language)

	return HeroCopy{
		Eyebrow: localizeHeroField(
			value.Eyebrow, language, DefaultHeroEyebrow, heroCopySpanish.Eyebrow,
		),
		Title: localizeHeroField(
			value.Title, language, DefaultHeroTitle, heroCopySpanish.Title,
		),
		TitleAccent: localizeHeroField(
			value.TitleAccent, language, DefaultHeroTitleAccent, heroCopySpanish.TitleAccent,
		),
		Lead: localizeHeroField(
			value.Lead, language, DefaultHeroLead, heroCopySpanish.Lead,
		),
		Point1: localizeHeroField(
			value.Point1, language, DefaultHeroPoint1, heroCopySpanish.Point1,
		),
		Point2: localizeHeroField(
			value.Point2, language, DefaultHeroPoint2, heroCopySpanish.Point2,
		),
		Point3: localizeHeroField(
			value.Point3, language, DefaultHeroPoint3, heroCopySpanish.Point3,
		),
		BadgeLabel: localizeHeroField(
			value.BadgeLabel, language, DefaultHeroBadgeLabel, heroCopySpanish.BadgeLabel,
		),
		BadgeText: localizeHeroField(
			value.BadgeText, language, DefaultHeroBadgeText, heroCopySpanish.BadgeText,
		),
	}
}
