package settings

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

type Service struct {
	DB *sql.DB
}

// Get returns the single settings row. The row is created by InitSchema for
// every installation; the fallback keeps a manually prepared database usable.
func (s *Service) Get() (SiteSettings, error) {
	var (
		showPrices int
		currency   string
	)

	err := s.DB.QueryRow(`
		SELECT show_prices, currency
		FROM site_settings
		WHERE id = 1
	`).Scan(&showPrices, &currency)

	if errors.Is(err, sql.ErrNoRows) {
		if _, err := s.DB.Exec(`
			INSERT OR IGNORE INTO site_settings (id, show_prices, currency)
			VALUES (1, 1, 'RUB')
		`); err != nil {
			return SiteSettings{}, fmt.Errorf("create site settings: %w", err)
		}

		return SiteSettings{ShowPrices: true, Currency: DefaultCurrency}, nil
	}
	if err != nil {
		return SiteSettings{}, fmt.Errorf("get site settings: %w", err)
	}

	if !IsValidCurrency(currency) {
		currency = NormalizeCurrency(currency)
	}

	return SiteSettings{
		ShowPrices: showPrices != 0,
		Currency:   currency,
	}, nil
}

func (s *Service) Update(input UpdateInput) (SiteSettings, error) {
	if _, err := s.Get(); err != nil {
		return SiteSettings{}, err
	}

	var (
		showPrices any
		currency   any
	)

	if input.ShowPrices != nil {
		if *input.ShowPrices {
			showPrices = 1
		} else {
			showPrices = 0
		}
	}

	if input.Currency != nil {
		value := strings.ToUpper(strings.TrimSpace(*input.Currency))
		if !IsValidCurrency(value) {
			return SiteSettings{}, ErrInvalidCurrency
		}
		currency = value
	}

	_, err := s.DB.Exec(`
		UPDATE site_settings
		SET show_prices = COALESCE(?, show_prices),
		    currency = COALESCE(?, currency),
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = 1
	`, showPrices, currency)
	if err != nil {
		return SiteSettings{}, fmt.Errorf("update site settings: %w", err)
	}

	return s.Get()
}
