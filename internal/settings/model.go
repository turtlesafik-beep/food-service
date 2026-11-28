package settings

import "strings"

const (
	CurrencyRUB = "RUB"
	CurrencyUSD = "USD"
	CurrencyARS = "ARS"

	DefaultCurrency = CurrencyRUB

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
}

// UpdateInput allows a partial update. Omitted fields keep their stored value.
// LogoURL is intentionally not accepted here: the image is set only by the
// authenticated upload/delete endpoints.
type UpdateInput struct {
	ShowPrices *bool   `json:"show_prices"`
	Currency   *string `json:"currency"`
	BrandName  *string `json:"brand_name"`
	ShowLogo   *bool   `json:"show_logo"`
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
