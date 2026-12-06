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
		showPrices       int
		currency         string
		brandName        string
		logoURL          string
		showLogo         int
		heroPhotoURL     string
		contactsJSON     string
		heroCopyJSON     string
		galleryCopyJSON  string
		coverageCopyJSON string
		coverageJSON     string
		stepsJSON        string
		stepsCopyJSON    string
	)

	err := s.DB.QueryRow(`
		SELECT show_prices, currency, brand_name, logo_url, show_logo,
		       hero_photo_url, contacts_json, hero_copy_json, gallery_copy_json,
		       coverage_copy_json, coverage_json, steps_json, steps_copy_json
		FROM site_settings
		WHERE id = 1
	`).Scan(
		&showPrices, &currency, &brandName, &logoURL, &showLogo,
		&heroPhotoURL, &contactsJSON, &heroCopyJSON, &galleryCopyJSON,
		&coverageCopyJSON, &coverageJSON, &stepsJSON, &stepsCopyJSON,
	)

	if errors.Is(err, sql.ErrNoRows) {
		if _, err := s.DB.Exec(`
			INSERT OR IGNORE INTO site_settings (id, show_prices, currency, brand_name)
			VALUES (1, 1, 'RUB', ?)
		`, DefaultBrandName); err != nil {
			return SiteSettings{}, fmt.Errorf("create site settings: %w", err)
		}

		return SiteSettings{
			ShowPrices:   true,
			Currency:     DefaultCurrency,
			BrandName:    DefaultBrandName,
			HeroCopy:     DefaultHeroCopy,
			GalleryCopy:  DefaultGalleryCopy,
			CoverageCopy: DefaultCoverageCopy,
			Steps:        cloneSteps(DefaultSteps),
			StepsCopy:    DefaultStepsCopy,
		}, nil
	}
	if err != nil {
		return SiteSettings{}, fmt.Errorf("get site settings: %w", err)
	}

	if !IsValidCurrency(currency) {
		currency = NormalizeCurrency(currency)
	}

	logoURL = strings.TrimSpace(logoURL)
	heroPhotoURL = strings.TrimSpace(heroPhotoURL)
	storedSteps := ParseSteps(stepsJSON)

	return SiteSettings{
		ShowPrices: showPrices != 0,
		Currency:   currency,
		BrandName:  NormalizeBrandName(brandName),
		LogoURL:    logoURL,
		// A logo cannot be shown when no file is configured. The handler also
		// verifies that the referenced file still exists.
		ShowLogo:        showLogo != 0 && logoURL != "",
		HeroPhotoURL:    heroPhotoURL,
		Contacts:        ParseContacts(contactsJSON),
		HeroCopy:        ResolveHeroCopy(ParseHeroCopyOverrides(heroCopyJSON)),
		GalleryCopy:     ResolveGalleryCopy(ParseGalleryCopyOverrides(galleryCopyJSON)),
		CoverageCopy:    ResolveCoverageCopy(ParseCoverageCopyOverrides(coverageCopyJSON)),
		CoverageZones:   ParseCoverageZones(coverageJSON),
		Steps:           ResolveSteps(storedSteps),
		StepsCopy:       ResolveStepsCopy(ParseStepsCopyOverrides(stepsCopyJSON)),
		stepsConfigured: storedSteps != nil,
	}, nil
}

// heroCopyOverrides reads only the administrator layer. The original texts are
// code constants and are never read from or written to the database.
func (s *Service) heroCopyOverrides() (HeroCopyOverrides, error) {
	var raw string
	err := s.DB.QueryRow(`
		SELECT hero_copy_json
		FROM site_settings
		WHERE id = 1
	`).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return HeroCopyOverrides{}, nil
	}
	if err != nil {
		return HeroCopyOverrides{}, fmt.Errorf("read hero copy overrides: %w", err)
	}
	return ParseHeroCopyOverrides(raw), nil
}

// galleryCopyOverrides reads only the administrator layer of the gallery title
// block. The original texts are code constants and are never read from or
// written to the database.
func (s *Service) galleryCopyOverrides() (GalleryCopyOverrides, error) {
	var raw string
	err := s.DB.QueryRow(`
		SELECT gallery_copy_json
		FROM site_settings
		WHERE id = 1
	`).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return GalleryCopyOverrides{}, nil
	}
	if err != nil {
		return GalleryCopyOverrides{}, fmt.Errorf("read gallery copy overrides: %w", err)
	}
	return ParseGalleryCopyOverrides(raw), nil
}

// coverageCopyOverrides reads only the administrator layer of the coverage page
// heading. The original texts are code constants and are never read from or
// written to the database.
func (s *Service) coverageCopyOverrides() (CoverageCopyOverrides, error) {
	var raw string
	err := s.DB.QueryRow(`
		SELECT coverage_copy_json
		FROM site_settings
		WHERE id = 1
	`).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return CoverageCopyOverrides{}, nil
	}
	if err != nil {
		return CoverageCopyOverrides{}, fmt.Errorf("read coverage copy overrides: %w", err)
	}
	return ParseCoverageCopyOverrides(raw), nil
}

// stepsCopyOverrides reads only the administrator layer of the "how it works"
// block heading. The original texts are code constants and are never read from
// or written to the database.
func (s *Service) stepsCopyOverrides() (StepsCopyOverrides, error) {
	var raw string
	err := s.DB.QueryRow(`
		SELECT steps_copy_json
		FROM site_settings
		WHERE id = 1
	`).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return StepsCopyOverrides{}, nil
	}
	if err != nil {
		return StepsCopyOverrides{}, fmt.Errorf("read steps copy overrides: %w", err)
	}
	return ParseStepsCopyOverrides(raw), nil
}

func (s *Service) Update(input UpdateInput) (SiteSettings, error) {
	current, err := s.Get()
	if err != nil {
		return SiteSettings{}, err
	}

	var (
		showPrices       any
		currency         any
		brandName        any
		showLogo         any
		contactsJSON     any
		heroCopyJSON     any
		galleryCopyJSON  any
		coverageCopyJSON any
		coverageJSON     any
		stepsJSON        any
		stepsCopyJSON    any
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

	if input.BrandName != nil {
		brandName = NormalizeBrandName(*input.BrandName)
	}

	if input.ShowLogo != nil {
		if *input.ShowLogo && current.LogoURL == "" {
			return SiteSettings{}, ErrLogoNotUploaded
		}
		if *input.ShowLogo {
			showLogo = 1
		} else {
			showLogo = 0
		}
	}

	if input.Contacts != nil {
		contacts, err := NormalizeContacts(*input.Contacts)
		if err != nil {
			return SiteSettings{}, err
		}
		encoded, err := MarshalContacts(contacts)
		if err != nil {
			return SiteSettings{}, fmt.Errorf("encode site contacts: %w", err)
		}
		contactsJSON = encoded
	}

	if input.ResetHeroCopy != nil && *input.ResetHeroCopy {
		// Clearing the override column restores every original text at once.
		// DefaultHeroCopy itself is never modified.
		heroCopyJSON = ""
	} else if input.HeroCopy != nil {
		currentOverrides, err := s.heroCopyOverrides()
		if err != nil {
			return SiteSettings{}, err
		}
		merged, err := ApplyHeroCopyInput(currentOverrides, *input.HeroCopy)
		if err != nil {
			return SiteSettings{}, err
		}
		encoded, err := MarshalHeroCopyOverrides(merged)
		if err != nil {
			return SiteSettings{}, fmt.Errorf("encode hero copy: %w", err)
		}
		heroCopyJSON = encoded
	}

	if input.ResetGalleryCopy != nil && *input.ResetGalleryCopy {
		// Clearing the override column restores every original gallery text at
		// once. DefaultGalleryCopy itself is never modified.
		galleryCopyJSON = ""
	} else if input.GalleryCopy != nil {
		currentOverrides, err := s.galleryCopyOverrides()
		if err != nil {
			return SiteSettings{}, err
		}
		merged, err := ApplyGalleryCopyInput(currentOverrides, *input.GalleryCopy)
		if err != nil {
			return SiteSettings{}, err
		}
		encoded, err := MarshalGalleryCopyOverrides(merged)
		if err != nil {
			return SiteSettings{}, fmt.Errorf("encode gallery copy: %w", err)
		}
		galleryCopyJSON = encoded
	}

	if input.ResetCoverageCopy != nil && *input.ResetCoverageCopy {
		// Clearing the override column restores every original coverage text at
		// once. DefaultCoverageCopy itself is never modified.
		coverageCopyJSON = ""
	} else if input.CoverageCopy != nil {
		currentOverrides, err := s.coverageCopyOverrides()
		if err != nil {
			return SiteSettings{}, err
		}
		merged, err := ApplyCoverageCopyInput(currentOverrides, *input.CoverageCopy)
		if err != nil {
			return SiteSettings{}, err
		}
		encoded, err := MarshalCoverageCopyOverrides(merged)
		if err != nil {
			return SiteSettings{}, fmt.Errorf("encode coverage copy: %w", err)
		}
		coverageCopyJSON = encoded
	}

	if input.CoverageZones != nil {
		zones, err := NormalizeCoverageZones(*input.CoverageZones)
		if err != nil {
			return SiteSettings{}, err
		}
		encoded, err := MarshalCoverageZones(zones)
		if err != nil {
			return SiteSettings{}, fmt.Errorf("encode coverage zones: %w", err)
		}
		coverageJSON = encoded
	}

	if input.Steps != nil {
		steps, err := NormalizeSteps(*input.Steps)
		if err != nil {
			return SiteSettings{}, err
		}
		encoded, err := MarshalSteps(steps)
		if err != nil {
			return SiteSettings{}, fmt.Errorf("encode steps: %w", err)
		}
		stepsJSON = encoded
	}

	if input.ResetStepsCopy != nil && *input.ResetStepsCopy {
		// Clearing the override column restores every original heading text at
		// once. DefaultStepsCopy itself is never modified.
		stepsCopyJSON = ""
	} else if input.StepsCopy != nil {
		currentOverrides, err := s.stepsCopyOverrides()
		if err != nil {
			return SiteSettings{}, err
		}
		merged, err := ApplyStepsCopyInput(currentOverrides, *input.StepsCopy)
		if err != nil {
			return SiteSettings{}, err
		}
		encoded, err := MarshalStepsCopyOverrides(merged)
		if err != nil {
			return SiteSettings{}, fmt.Errorf("encode steps copy: %w", err)
		}
		stepsCopyJSON = encoded
	}

	_, err = s.DB.Exec(`
		UPDATE site_settings
		SET show_prices = COALESCE(?, show_prices),
		    currency = COALESCE(?, currency),
		    brand_name = COALESCE(?, brand_name),
		    show_logo = COALESCE(?, show_logo),
		    contacts_json = COALESCE(?, contacts_json),
		    hero_copy_json = COALESCE(?, hero_copy_json),
		    gallery_copy_json = COALESCE(?, gallery_copy_json),
		    coverage_copy_json = COALESCE(?, coverage_copy_json),
		    coverage_json = COALESCE(?, coverage_json),
		    steps_json = COALESCE(?, steps_json),
		    steps_copy_json = COALESCE(?, steps_copy_json),
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = 1
	`, showPrices, currency, brandName, showLogo, contactsJSON, heroCopyJSON, galleryCopyJSON, coverageCopyJSON, coverageJSON, stepsJSON, stepsCopyJSON)
	if err != nil {
		return SiteSettings{}, fmt.Errorf("update site settings: %w", err)
	}

	return s.Get()
}

// SetLogo stores the uploaded logo location and returns the previous one so
// the caller can delete the replaced file. It does not change the visibility
// switch: the administrator explicitly enables the logo.
func (s *Service) SetLogo(logoURL string) (string, error) {
	if _, err := s.Get(); err != nil {
		return "", err
	}

	var previous string
	if err := s.DB.QueryRow(`SELECT logo_url FROM site_settings WHERE id = 1`).Scan(&previous); err != nil {
		return "", fmt.Errorf("read previous site logo: %w", err)
	}

	if _, err := s.DB.Exec(`
		UPDATE site_settings
		SET logo_url = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = 1
	`, strings.TrimSpace(logoURL)); err != nil {
		return "", fmt.Errorf("save site logo: %w", err)
	}

	return strings.TrimSpace(previous), nil
}

// ClearLogo removes the logo association, forces the visibility switch off and
// returns the previous URL so the caller can delete the file.
func (s *Service) ClearLogo() (string, error) {
	if _, err := s.Get(); err != nil {
		return "", err
	}

	var previous string
	if err := s.DB.QueryRow(`SELECT logo_url FROM site_settings WHERE id = 1`).Scan(&previous); err != nil {
		return "", fmt.Errorf("read site logo: %w", err)
	}

	if _, err := s.DB.Exec(`
		UPDATE site_settings
		SET logo_url = '', show_logo = 0, updated_at = CURRENT_TIMESTAMP
		WHERE id = 1
	`); err != nil {
		return "", fmt.Errorf("remove site logo: %w", err)
	}

	return strings.TrimSpace(previous), nil
}

// SetHeroPhoto stores the uploaded home page photo and returns the previous
// one so the caller can delete the replaced file.
func (s *Service) SetHeroPhoto(heroPhotoURL string) (string, error) {
	if _, err := s.Get(); err != nil {
		return "", err
	}

	var previous string
	if err := s.DB.QueryRow(`SELECT hero_photo_url FROM site_settings WHERE id = 1`).Scan(&previous); err != nil {
		return "", fmt.Errorf("read previous hero photo: %w", err)
	}

	if _, err := s.DB.Exec(`
		UPDATE site_settings
		SET hero_photo_url = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = 1
	`, strings.TrimSpace(heroPhotoURL)); err != nil {
		return "", fmt.Errorf("save hero photo: %w", err)
	}

	return strings.TrimSpace(previous), nil
}

// ClearHeroPhoto removes the association and returns the previous URL so the
// caller can delete the file. The public home page falls back to its original
// illustration when the URL is empty.
func (s *Service) ClearHeroPhoto() (string, error) {
	if _, err := s.Get(); err != nil {
		return "", err
	}

	var previous string
	if err := s.DB.QueryRow(`SELECT hero_photo_url FROM site_settings WHERE id = 1`).Scan(&previous); err != nil {
		return "", fmt.Errorf("read hero photo: %w", err)
	}

	if _, err := s.DB.Exec(`
		UPDATE site_settings
		SET hero_photo_url = '', updated_at = CURRENT_TIMESTAMP
		WHERE id = 1
	`); err != nil {
		return "", fmt.Errorf("remove hero photo: %w", err)
	}

	return strings.TrimSpace(previous), nil
}
