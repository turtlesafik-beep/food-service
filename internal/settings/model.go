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
}

// Contact is one entry of the public contact list. JSON tags are also used by
// the backup manifest, so archives stay readable without a separate format.
// ShowQR is optional: older rows and archives without the field decode to
// false, which keeps every existing contact unchanged.
type Contact struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	ShowQR bool   `json:"show_qr"`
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
	for _, item := range input {
		name := strings.TrimSpace(item.Name)
		value := strings.TrimSpace(item.Value)
		if name == "" && value == "" {
			continue
		}
		contacts = append(contacts, Contact{Name: name, Value: value, ShowQR: item.ShowQR})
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
	for _, item := range stored {
		name := strings.TrimSpace(item.Name)
		value := strings.TrimSpace(item.Value)
		if name == "" || value == "" {
			continue
		}
		if len([]rune(name)) > MaxContactNameLength || len([]rune(value)) > MaxContactValueLength {
			continue
		}
		contacts = append(contacts, Contact{Name: name, Value: value, ShowQR: item.ShowQR})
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
