package settings

import (
	"encoding/json"
	"strings"
)

const (
	CurrencyRUB = "RUB"
	CurrencyUSD = "USD"
	CurrencyARS = "ARS"

	DefaultCurrency = CurrencyRUB

	// MaxContacts bounds the public contact list so a single settings row can
	// never grow without limit. The admin editor follows the same limit.
	MaxContacts = 50

	// MaxOrderNoticeContacts bounds how many contacts appear in the order
	// confirmation notice. The admin editor enforces the same limit.
	MaxOrderNoticeContacts = 2

	MaxContactNameLength  = 120
	MaxContactValueLength = 500

	// DefaultBrandName is used for fresh installations and whenever a saved
	// brand name is blank.
	DefaultBrandName = "Tatiana al sabor"

	// LogoURLPrefix matches the existing dish photo storage and serving route.
	// Site logos reuse that proven upload directory and media endpoint.
	LogoURLPrefix = "/media/dishes/"

	// legacyCurrencyMXN was briefly supported. Existing databases may still
	// contain it, so reads and the schema migration translate it to ARS.
	legacyCurrencyMXN = "MXN"
)

// SiteSettings is the public configuration of the storefront. Prices and
// totals are never changed by these values; the currency only changes the
// label shown to customers.
type SiteSettings struct {
	ShowPrices bool   `json:"show_prices"`
	Currency   string `json:"currency"`
	BrandName  string `json:"brand_name"`
	LogoURL    string `json:"logo_url"`
	ShowLogo   bool   `json:"show_logo"`
	// HeroPhotoURL replaces the built-in illustration on the public home page.
	// An empty value means the original illustration is shown.
	HeroPhotoURL string `json:"hero_photo_url"`
	// Contacts is the ordered list shown in the public contacts block. Both
	// fields are free-form: the owner decides what to add.
	Contacts []Contact `json:"contacts"`
	// HeroCopy is the effective welcome block. Original texts come from
	// DefaultHeroCopy; only administrator overrides are stored in SQLite.
	HeroCopy HeroCopy `json:"hero_copy"`
	// GalleryCopy is the effective title block of the public gallery page.
	// Original texts come from DefaultGalleryCopy; only administrator
	// overrides are stored in SQLite.
	GalleryCopy GalleryCopy `json:"gallery_copy"`
	// CoverageCopy is the effective heading block of the public coverage page.
	// Original texts come from DefaultCoverageCopy; only administrator
	// overrides are stored in SQLite.
	CoverageCopy CoverageCopy `json:"coverage_copy"`
	// CoverageZones is the ordered list of served Buenos Aires barrio IDs.
	// A nil slice means "not configured yet" and the public page treats every
	// known zone as served. An explicitly empty slice means no zones are
	// served.
	CoverageZones []string `json:"coverage_zones"`
	// Steps is the ordered "how it works" block of the public home page.
	// Original texts come from DefaultSteps; only administrator-defined lists
	// are stored in SQLite.
	Steps []Step `json:"steps"`
	// StepsCopy is the effective heading of the "how it works" block on the
	// public home page. Original texts come from DefaultStepsCopy; only
	// administrator overrides are stored in SQLite.
	StepsCopy StepsCopy `json:"steps_copy"`

	// stepsConfigured distinguishes the built-in three steps from a list saved
	// by the administrator. It is internal: the public endpoint uses it to keep
	// the historical price-free default wording when prices are hidden.
	stepsConfigured bool
}

// MaxCoverageZones bounds the stored coverage list. Buenos Aires has 48
// official barrios; the extra room only keeps validation future-proof.
const MaxCoverageZones = 64

// MaxCoverageZoneIDLength bounds one stable barrio identifier.
const MaxCoverageZoneIDLength = 80

// Contact is one entry of the public contact list. JSON tags are also used by
// the backup manifest, so archives stay readable without a separate format.
// ShowQR is optional: older rows and archives without the field decode to
// false, which keeps every existing contact unchanged.
//
// OrderNotice marks a contact shown in the notification on the order
// confirmation page. It lives on the contact itself so selecting it does not
// need a second settings store; up to MaxOrderNoticeContacts contacts may
// carry the mark, and no mark means the notification is hidden.
type Contact struct {
	Name        string `json:"name"`
	Value       string `json:"value"`
	ShowQR      bool   `json:"show_qr"`
	OrderNotice bool   `json:"order_notice"`
}

// UpdateInput allows a partial update. Omitted fields keep their stored value.
// LogoURL is intentionally not accepted here: the image is set only by the
// authenticated upload/delete endpoints.
type UpdateInput struct {
	ShowPrices *bool   `json:"show_prices"`
	Currency   *string `json:"currency"`
	BrandName  *string `json:"brand_name"`
	ShowLogo   *bool   `json:"show_logo"`
	// Contacts replaces the whole ordered list when present. A pointer keeps
	// "not sent" distinct from an explicitly empty list.
	Contacts *[]Contact `json:"contacts"`
	// HeroCopy updates the welcome block overrides. Omitted fields keep their
	// current override; explicitly blank fields hide that element until reset.
	HeroCopy *HeroCopyInput `json:"hero_copy"`
	// ResetHeroCopy removes every welcome block override in one request. The
	// original texts are never touched: they live in DefaultHeroCopy.
	ResetHeroCopy *bool `json:"reset_hero_copy"`
	// GalleryCopy updates the gallery title block overrides. Omitted fields
	// keep their current override; explicitly blank fields hide that element
	// until reset.
	GalleryCopy *GalleryCopyInput `json:"gallery_copy"`
	// ResetGalleryCopy removes every gallery title override in one request. The
	// original texts are never touched: they live in DefaultGalleryCopy.
	ResetGalleryCopy *bool `json:"reset_gallery_copy"`
	// CoverageCopy updates the coverage page heading overrides. Omitted fields
	// keep their current override; explicitly blank fields hide that element
	// until reset.
	CoverageCopy *CoverageCopyInput `json:"coverage_copy"`
	// ResetCoverageCopy removes every coverage heading override in one request.
	// The original texts are never touched: they live in DefaultCoverageCopy.
	ResetCoverageCopy *bool `json:"reset_coverage_copy"`
	// CoverageZones replaces the served barrio list when present. A pointer
	// keeps "not sent" distinct from an explicitly empty list.
	CoverageZones *[]string `json:"coverage_zones"`
	// Steps replaces the whole ordered step list when present. A pointer keeps
	// "not sent" distinct from a list that was explicitly sent.
	Steps *[]Step `json:"steps"`
	// StepsCopy updates the heading overrides of the "how it works" block.
	// Omitted fields keep their current override; explicitly blank fields hide
	// that element until reset.
	StepsCopy *StepsCopyInput `json:"steps_copy"`
	// ResetStepsCopy removes every heading override of the "how it works"
	// block in one request. The original texts are never touched: they live in
	// DefaultStepsCopy.
	ResetStepsCopy *bool `json:"reset_steps_copy"`
}

func IsValidCurrency(currency string) bool {
	switch currency {
	case CurrencyRUB, CurrencyUSD, CurrencyARS:
		return true
	default:
		return false
	}
}

// NormalizeCurrency maps legacy and unknown stored values to a supported
// currency. An old MXN value becomes ARS without changing any price.
func NormalizeCurrency(currency string) string {
	if currency == legacyCurrencyMXN {
		return CurrencyARS
	}
	if IsValidCurrency(currency) {
		return currency
	}
	return DefaultCurrency
}

// NormalizeBrandName trims accidental surrounding whitespace and keeps the
// storefront branded when an empty value is submitted.
func NormalizeBrandName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return DefaultBrandName
	}
	return name
}

// NormalizeContacts trims the fields, silently drops rows left completely
// blank (for example a newly added but unfilled editor row) and rejects rows
// where only one of the two values was filled in.
func NormalizeContacts(input []Contact) ([]Contact, error) {
	contacts := make([]Contact, 0, len(input))
	noticeSelected := 0
	for _, item := range input {
		name := strings.TrimSpace(item.Name)
		value := strings.TrimSpace(item.Value)
		if name == "" && value == "" {
			continue
		}

		// The order notification shows at most MaxOrderNoticeContacts
		// contacts. If a malformed request marks more, the first ones win
		// instead of failing the whole settings update.
		orderNotice := item.OrderNotice && noticeSelected < MaxOrderNoticeContacts
		if orderNotice {
			noticeSelected++
		}

		contacts = append(contacts, Contact{
			Name:        name,
			Value:       value,
			ShowQR:      item.ShowQR,
			OrderNotice: orderNotice,
		})
	}

	if err := ValidateContacts(contacts); err != nil {
		return nil, err
	}
	return contacts, nil
}

// ValidateContacts checks the list without changing it. Restore uses this to
// reject malformed manifests before any current data is replaced.
func ValidateContacts(contacts []Contact) error {
	if len(contacts) > MaxContacts {
		return ErrTooManyContacts
	}
	for _, item := range contacts {
		name := strings.TrimSpace(item.Name)
		value := strings.TrimSpace(item.Value)
		if name == "" || value == "" {
			return ErrInvalidContact
		}
		if name != item.Name || value != item.Value {
			return ErrInvalidContact
		}
		if len([]rune(name)) > MaxContactNameLength || len([]rune(value)) > MaxContactValueLength {
			return ErrContactTooLong
		}
	}
	return nil
}

// ParseContacts decodes the value stored in site_settings.contacts_json.
// Invalid or stale JSON never breaks the public site or a backup: it simply
// means there are no contacts. Entries without both fields are ignored.
func ParseContacts(raw string) []Contact {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []Contact{}
	}

	var stored []Contact
	if err := json.Unmarshal([]byte(raw), &stored); err != nil {
		return []Contact{}
	}

	contacts := make([]Contact, 0, len(stored))
	noticeSelected := 0
	for _, item := range stored {
		name := strings.TrimSpace(item.Name)
		value := strings.TrimSpace(item.Value)
		if name == "" || value == "" {
			continue
		}
		if len([]rune(name)) > MaxContactNameLength || len([]rune(value)) > MaxContactValueLength {
			continue
		}

		orderNotice := item.OrderNotice && noticeSelected < MaxOrderNoticeContacts
		if orderNotice {
			noticeSelected++
		}

		contacts = append(contacts, Contact{
			Name:        name,
			Value:       value,
			ShowQR:      item.ShowQR,
			OrderNotice: orderNotice,
		})
	}
	return contacts
}

// MarshalContacts encodes a normalized list for site_settings.contacts_json.
func MarshalContacts(contacts []Contact) (string, error) {
	if contacts == nil {
		contacts = []Contact{}
	}

	data, err := json.Marshal(contacts)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// validCoverageZoneID accepts the stable slug form used by the local barrio
// dataset: lowercase latin letters and digits separated by single dashes.
func validCoverageZoneID(value string) bool {
	if value == "" || len(value) > MaxCoverageZoneIDLength {
		return false
	}
	if value[0] == '-' || value[len(value)-1] == '-' {
		return false
	}
	previousDash := false
	for _, char := range value {
		switch {
		case char >= 'a' && char <= 'z':
			previousDash = false
		case char >= '0' && char <= '9':
			previousDash = false
		case char == '-':
			if previousDash {
				return false
			}
			previousDash = true
		default:
			return false
		}
	}
	return true
}

// NormalizeCoverageZones trims, lowercases and deduplicates the submitted
// identifiers. Invalid values are rejected instead of silently disappearing so
// the administrator sees that the saved list and the map would diverge.
func NormalizeCoverageZones(input []string) ([]string, error) {
	zones := make([]string, 0, len(input))
	seen := make(map[string]bool, len(input))

	for _, item := range input {
		value := strings.ToLower(strings.TrimSpace(item))
		if value == "" {
			continue
		}
		if !validCoverageZoneID(value) {
			return nil, ErrInvalidCoverageZone
		}
		if seen[value] {
			continue
		}
		seen[value] = true
		zones = append(zones, value)
	}

	if len(zones) > MaxCoverageZones {
		return nil, ErrTooManyCoverageZones
	}
	return zones, nil
}

// ParseCoverageZones decodes site_settings.coverage_json. An empty column means
// the administrator has not configured coverage yet and is represented by a
// nil slice (all zones served). Stored invalid entries never break the public
// page: they are ignored.
func ParseCoverageZones(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return nil
	}

	var stored []string
	if err := json.Unmarshal([]byte(raw), &stored); err != nil {
		return nil
	}

	zones := make([]string, 0, len(stored))
	seen := make(map[string]bool, len(stored))
	for _, item := range stored {
		value := strings.ToLower(strings.TrimSpace(item))
		if !validCoverageZoneID(value) || seen[value] {
			continue
		}
		if len(zones) >= MaxCoverageZones {
			break
		}
		seen[value] = true
		zones = append(zones, value)
	}
	return zones
}

// MarshalCoverageZones encodes a normalized list for site_settings.coverage_json.
func MarshalCoverageZones(zones []string) (string, error) {
	if zones == nil {
		zones = []string{}
	}

	data, err := json.Marshal(zones)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
