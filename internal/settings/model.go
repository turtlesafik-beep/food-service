package settings

const (
	CurrencyRUB = "RUB"
	CurrencyUSD = "USD"
	CurrencyARS = "ARS"

	DefaultCurrency = CurrencyRUB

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
}

// UpdateInput allows a partial update. Omitted fields keep their stored value.
type UpdateInput struct {
	ShowPrices *bool   `json:"show_prices"`
	Currency   *string `json:"currency"`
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
