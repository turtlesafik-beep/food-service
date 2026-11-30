package settings

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// These strings are the exact texts displayed by the original gallery markup,
// extended with the Spanish translation in the shared "Russian | Spanish"
// format. Keeping them in a test makes an accidental change to the protected
// defaults immediately visible.
func TestDefaultGalleryCopyMatchesOriginalMarkup(t *testing.T) {
	want := GalleryCopy{
		Eyebrow:     "Наши мероприятия | Nuestros eventos",
		Title:       "Вкусные | Deliciosos",
		TitleAccent: "воспоминания | recuerdos",
		Lead: "Свадьбы, дни рождения и юбилеи, для которых мы готовили и накрывали столы. " +
			"Нажмите на фотографию, чтобы рассмотреть её крупнее. | " +
			"Bodas, cumpleaños y aniversarios para los que preparamos la comida y montamos las mesas. " +
			"Elige una fotografía para verla más de cerca.",
	}

	if DefaultGalleryCopy != want {
		t.Fatalf("DefaultGalleryCopy = %#v, want original markup texts %#v", DefaultGalleryCopy, want)
	}
}

func galleryString(value string) *string {
	return &value
}

func TestNewInstallationUsesOriginalGalleryCopy(t *testing.T) {
	service := newTestService(t)

	value, err := service.Get()
	if err != nil {
		t.Fatalf("get default settings: %v", err)
	}
	if value.GalleryCopy != DefaultGalleryCopy {
		t.Fatalf("default gallery copy = %#v, want %#v", value.GalleryCopy, DefaultGalleryCopy)
	}

	var stored string
	if err := service.DB.QueryRow(
		`SELECT gallery_copy_json FROM site_settings WHERE id = 1`,
	).Scan(&stored); err != nil {
		t.Fatalf("read stored gallery copy: %v", err)
	}
	if stored != "" {
		t.Fatalf("stored gallery copy = %q, want empty override storage", stored)
	}
}

func TestGalleryCopyOverridesPersist(t *testing.T) {
	service := newTestService(t)

	custom := GalleryCopyInput{
		Eyebrow:     galleryString("  Наши праздники  "),
		Title:       galleryString("Яркие"),
		TitleAccent: galleryString("моменты"),
		Lead:        galleryString("  Новый текст галереи.  "),
	}

	value, err := service.Update(UpdateInput{GalleryCopy: &custom})
	if err != nil {
		t.Fatalf("save gallery copy: %v", err)
	}
	if value.GalleryCopy.Eyebrow != "Наши праздники" || value.GalleryCopy.Lead != "Новый текст галереи." {
		t.Fatalf("saved gallery copy = %#v, want trimmed values", value.GalleryCopy)
	}

	// A fresh service reads the overrides back from SQLite.
	reopened := &Service{DB: service.DB}
	reloaded, err := reopened.Get()
	if err != nil {
		t.Fatalf("reload settings: %v", err)
	}
	if reloaded.GalleryCopy.TitleAccent != "моменты" || reloaded.GalleryCopy.Title != "Яркие" {
		t.Fatalf("reloaded gallery copy = %#v", reloaded.GalleryCopy)
	}
}

func TestGalleryCopyOverridesDistinguishMissingFromExplicitEmpty(t *testing.T) {
	// A missing key means "use the original text".
	missing := ParseGalleryCopyOverrides(`{"title":"Новый заголовок"}`)
	if missing.TitleAccent != nil {
		t.Fatalf("missing title_accent decoded as present: %#v", missing.TitleAccent)
	}
	if value := ResolveGalleryCopy(missing); value.TitleAccent != DefaultGalleryTitleAccent {
		t.Fatalf("missing title_accent = %q, want original %q", value.TitleAccent, DefaultGalleryTitleAccent)
	}

	// An explicitly stored empty string means "hide this element".
	hidden := ParseGalleryCopyOverrides(`{"title":"Новый заголовок","title_accent":""}`)
	if hidden.TitleAccent == nil || *hidden.TitleAccent != "" {
		t.Fatalf("explicit empty title_accent was lost: %#v", hidden.TitleAccent)
	}
	if value := ResolveGalleryCopy(hidden); value.TitleAccent != "" {
		t.Fatalf("explicit empty title_accent = %q, want hidden", value.TitleAccent)
	}
}

func TestExplicitlyEmptyGalleryFieldStaysHiddenAfterReload(t *testing.T) {
	service := newTestService(t)

	value, err := service.Update(UpdateInput{
		GalleryCopy: &GalleryCopyInput{TitleAccent: galleryString("   ")},
	})
	if err != nil {
		t.Fatalf("hide accent: %v", err)
	}
	if value.GalleryCopy.TitleAccent != "" {
		t.Fatalf("hidden accent = %q, want empty", value.GalleryCopy.TitleAccent)
	}
	if value.GalleryCopy.Title != DefaultGalleryTitle || value.GalleryCopy.Eyebrow != DefaultGalleryEyebrow {
		t.Fatalf("unrelated fields did not keep their defaults: %#v", value.GalleryCopy)
	}

	var stored string
	if err := service.DB.QueryRow(
		`SELECT gallery_copy_json FROM site_settings WHERE id = 1`,
	).Scan(&stored); err != nil {
		t.Fatalf("read stored gallery copy: %v", err)
	}
	overrides := ParseGalleryCopyOverrides(stored)
	if overrides.TitleAccent == nil || *overrides.TitleAccent != "" {
		t.Fatalf("stored accent = %#v, want explicit empty override", overrides.TitleAccent)
	}
	if overrides.Title != nil {
		t.Fatalf("stored title unexpectedly became an override: %#v", overrides.Title)
	}

	// A reload must keep the field hidden instead of restoring the original.
	reopened := &Service{DB: service.DB}
	reloaded, err := reopened.Get()
	if err != nil {
		t.Fatalf("reload settings: %v", err)
	}
	if reloaded.GalleryCopy.TitleAccent != "" {
		t.Fatalf("reloaded accent = %q, want hidden", reloaded.GalleryCopy.TitleAccent)
	}
}

func TestClearingOneGalleryFieldHidesOnlyThatField(t *testing.T) {
	service := newTestService(t)

	custom := GalleryCopyInput{
		Eyebrow:     galleryString("Подпись сверху"),
		Title:       galleryString("Первая часть"),
		TitleAccent: galleryString("Вторая часть"),
		Lead:        galleryString("Описание галереи"),
	}
	if _, err := service.Update(UpdateInput{GalleryCopy: &custom}); err != nil {
		t.Fatalf("save gallery copy: %v", err)
	}

	value, err := service.Update(UpdateInput{
		GalleryCopy: &GalleryCopyInput{Lead: galleryString("   ")},
	})
	if err != nil {
		t.Fatalf("hide lead: %v", err)
	}

	remaining := []struct {
		name string
		got  string
		want string
	}{
		{"eyebrow", value.GalleryCopy.Eyebrow, "Подпись сверху"},
		{"title", value.GalleryCopy.Title, "Первая часть"},
		{"title accent", value.GalleryCopy.TitleAccent, "Вторая часть"},
	}
	for _, field := range remaining {
		if field.got != field.want {
			t.Errorf("%s = %q, want %q", field.name, field.got, field.want)
		}
	}
	if value.GalleryCopy.Lead != "" {
		t.Fatalf("lead = %q, want hidden", value.GalleryCopy.Lead)
	}
}

func TestClearingAllGalleryFieldsHidesEverythingUntilReset(t *testing.T) {
	service := newTestService(t)

	allBlank := GalleryCopyInput{
		Eyebrow:     galleryString(""),
		Title:       galleryString(""),
		TitleAccent: galleryString(""),
		Lead:        galleryString(""),
	}
	value, err := service.Update(UpdateInput{GalleryCopy: &allBlank})
	if err != nil {
		t.Fatalf("clear all gallery copy: %v", err)
	}
	if value.GalleryCopy != (GalleryCopy{}) {
		t.Fatalf("all blank gallery copy = %#v, want every element hidden", value.GalleryCopy)
	}

	var stored string
	if err := service.DB.QueryRow(
		`SELECT gallery_copy_json FROM site_settings WHERE id = 1`,
	).Scan(&stored); err != nil {
		t.Fatalf("read stored gallery copy: %v", err)
	}
	if stored == "" {
		t.Fatalf("all blank gallery copy was stored as defaults instead of explicit hidden fields")
	}

	reopened := &Service{DB: service.DB}
	reloaded, err := reopened.Get()
	if err != nil {
		t.Fatalf("reload settings: %v", err)
	}
	if reloaded.GalleryCopy != (GalleryCopy{}) {
		t.Fatalf("reloaded all blank gallery copy = %#v, want hidden", reloaded.GalleryCopy)
	}

	reset := true
	value, err = service.Update(UpdateInput{ResetGalleryCopy: &reset})
	if err != nil {
		t.Fatalf("reset gallery copy: %v", err)
	}
	if value.GalleryCopy != DefaultGalleryCopy {
		t.Fatalf("gallery copy after reset = %#v, want all four originals", value.GalleryCopy)
	}
}

func TestGalleryTitleLinesHideIndependently(t *testing.T) {
	service := newTestService(t)

	// Only the accent line is shown.
	value, err := service.Update(UpdateInput{
		GalleryCopy: &GalleryCopyInput{Title: galleryString(""), TitleAccent: galleryString("Только акцент")},
	})
	if err != nil {
		t.Fatalf("hide title: %v", err)
	}
	if value.GalleryCopy.Title != "" || value.GalleryCopy.TitleAccent != "Только акцент" {
		t.Fatalf("accent-only state = %#v", value.GalleryCopy)
	}

	// Only the main title line is shown.
	value, err = service.Update(UpdateInput{
		GalleryCopy: &GalleryCopyInput{Title: galleryString("Только заголовок"), TitleAccent: galleryString("")},
	})
	if err != nil {
		t.Fatalf("hide accent: %v", err)
	}
	if value.GalleryCopy.Title != "Только заголовок" || value.GalleryCopy.TitleAccent != "" {
		t.Fatalf("title-only state = %#v", value.GalleryCopy)
	}

	// Both lines are hidden.
	value, err = service.Update(UpdateInput{
		GalleryCopy: &GalleryCopyInput{Title: galleryString(""), TitleAccent: galleryString("")},
	})
	if err != nil {
		t.Fatalf("hide both title lines: %v", err)
	}
	if value.GalleryCopy.Title != "" || value.GalleryCopy.TitleAccent != "" {
		t.Fatalf("both title lines = %#v, want hidden", value.GalleryCopy)
	}

	// A reload keeps every title decision.
	reopened := &Service{DB: service.DB}
	reloaded, err := reopened.Get()
	if err != nil {
		t.Fatalf("reload settings: %v", err)
	}
	if reloaded.GalleryCopy.Title != "" || reloaded.GalleryCopy.TitleAccent != "" {
		t.Fatalf("reloaded title lines = %#v, want hidden", reloaded.GalleryCopy)
	}
}

func TestResetGalleryCopyReturnsDefaultsAndClearsOnlyOverrides(t *testing.T) {
	service := newTestService(t)

	custom := GalleryCopyInput{
		Eyebrow:     galleryString("Другая подпись сверху"),
		Title:       galleryString("Другой заголовок"),
		TitleAccent: galleryString("Другой акцент"),
		Lead:        galleryString("Другое описание"),
	}
	if _, err := service.Update(UpdateInput{GalleryCopy: &custom}); err != nil {
		t.Fatalf("save gallery copy: %v", err)
	}
	if _, err := service.Update(UpdateInput{
		GalleryCopy: &GalleryCopyInput{TitleAccent: galleryString("")},
	}); err != nil {
		t.Fatalf("hide accent before reset: %v", err)
	}

	reset := true
	value, err := service.Update(UpdateInput{ResetGalleryCopy: &reset})
	if err != nil {
		t.Fatalf("reset gallery copy: %v", err)
	}
	if value.GalleryCopy != DefaultGalleryCopy {
		t.Fatalf("gallery copy after reset = %#v, want %#v", value.GalleryCopy, DefaultGalleryCopy)
	}
	if DefaultGalleryCopy.Title != DefaultGalleryTitle {
		t.Fatalf("reset modified the protected defaults: %#v", DefaultGalleryCopy)
	}

	var stored string
	if err := service.DB.QueryRow(
		`SELECT gallery_copy_json FROM site_settings WHERE id = 1`,
	).Scan(&stored); err != nil {
		t.Fatalf("read stored gallery copy: %v", err)
	}
	if stored != "" {
		t.Fatalf("reset left overrides in storage: %q", stored)
	}

	// Other settings are not touched by the reset.
	value, err = service.Get()
	if err != nil {
		t.Fatalf("get settings after reset: %v", err)
	}
	if !value.ShowPrices || value.Currency != CurrencyRUB || value.BrandName != DefaultBrandName {
		t.Fatalf("reset changed other settings: %+v", value)
	}
	if value.HeroCopy != DefaultHeroCopy {
		t.Fatalf("gallery reset changed the hero copy: %#v", value.HeroCopy)
	}
}

func TestCorruptGalleryCopyJSONFallsBackToDefaults(t *testing.T) {
	service := newTestService(t)

	for _, raw := range []string{
		`{not-json`,
		`{"title":"` + strings.Repeat("x", MaxGalleryCopyFieldLength+1) + `"}`,
	} {
		if _, err := service.DB.Exec(
			`UPDATE site_settings SET gallery_copy_json = ? WHERE id = 1`,
			raw,
		); err != nil {
			t.Fatalf("store corrupt gallery copy: %v", err)
		}

		value, err := service.Get()
		if err != nil {
			t.Fatalf("get with corrupt gallery copy: %v", err)
		}
		if value.GalleryCopy != DefaultGalleryCopy {
			t.Fatalf("corrupt gallery copy produced %#v, want defaults", value.GalleryCopy)
		}
	}

	// Saving new values repairs the stored JSON.
	value, err := service.Update(UpdateInput{
		GalleryCopy: &GalleryCopyInput{Title: galleryString("Исправленный заголовок")},
	})
	if err != nil {
		t.Fatalf("repair gallery copy: %v", err)
	}
	if value.GalleryCopy.Title != "Исправленный заголовок" {
		t.Fatalf("repaired title = %q", value.GalleryCopy.Title)
	}
}

func TestGalleryCopyRejectsOversizedText(t *testing.T) {
	service := newTestService(t)

	tooLong := strings.Repeat("я", MaxGalleryCopyFieldLength+1)
	_, err := service.Update(UpdateInput{
		GalleryCopy: &GalleryCopyInput{Lead: galleryString(tooLong)},
	})
	if !errors.Is(err, ErrGalleryTextTooLong) {
		t.Fatalf("oversized gallery copy error = %v, want ErrGalleryTextTooLong", err)
	}

	value, err := service.Get()
	if err != nil {
		t.Fatalf("get settings: %v", err)
	}
	if value.GalleryCopy != DefaultGalleryCopy {
		t.Fatalf("oversized update stored values: %#v", value.GalleryCopy)
	}
}

func TestPublicHandlerReturnsEffectiveGalleryCopy(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	recorder := httptest.NewRecorder()
	handler.GetPublic(recorder, httptest.NewRequest(http.MethodGet, "/api/settings", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("public settings status = %d", recorder.Code)
	}

	var initial SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&initial); err != nil {
		t.Fatalf("decode public settings: %v", err)
	}
	russianDefaults := LocalizeGalleryCopy(DefaultGalleryCopy, LanguageRU)
	if initial.GalleryCopy != russianDefaults {
		t.Fatalf("public gallery copy = %#v, want Russian defaults %#v", initial.GalleryCopy, russianDefaults)
	}

	if _, err := service.Update(UpdateInput{
		GalleryCopy: &GalleryCopyInput{
			Title: galleryString("Новый заголовок"),
			Lead:  galleryString("Новое описание"),
		},
	}); err != nil {
		t.Fatalf("save gallery copy: %v", err)
	}

	recorder = httptest.NewRecorder()
	handler.GetPublic(recorder, httptest.NewRequest(http.MethodGet, "/api/settings", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("public settings status after update = %d", recorder.Code)
	}

	var updated SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&updated); err != nil {
		t.Fatalf("decode updated public settings: %v", err)
	}
	if updated.GalleryCopy.Title != "Новый заголовок" || updated.GalleryCopy.Lead != "Новое описание" {
		t.Fatalf("public gallery copy after update = %#v", updated.GalleryCopy)
	}
	if updated.GalleryCopy.Eyebrow != LocalizeText(DefaultGalleryEyebrow, LanguageRU) ||
		updated.GalleryCopy.TitleAccent != LocalizeText(DefaultGalleryTitleAccent, LanguageRU) {
		t.Fatalf("omitted fields did not fall back to defaults: %#v", updated.GalleryCopy)
	}

	// The public API exposes an explicitly hidden field as an empty string so
	// the gallery can omit that element entirely.
	if _, err := service.Update(UpdateInput{
		GalleryCopy: &GalleryCopyInput{TitleAccent: galleryString("")},
	}); err != nil {
		t.Fatalf("hide title accent: %v", err)
	}

	recorder = httptest.NewRecorder()
	handler.GetPublic(recorder, httptest.NewRequest(http.MethodGet, "/api/settings", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("public settings status after hiding = %d", recorder.Code)
	}

	var hidden SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&hidden); err != nil {
		t.Fatalf("decode public settings after hiding: %v", err)
	}
	if hidden.GalleryCopy.TitleAccent != "" {
		t.Fatalf("public title accent = %q, want hidden", hidden.GalleryCopy.TitleAccent)
	}
	if hidden.GalleryCopy.Title != "Новый заголовок" {
		t.Fatalf("public main title = %q, want the saved value", hidden.GalleryCopy.Title)
	}
}

func TestPublicHandlerLocalizesGalleryCopy(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	if _, err := service.Update(UpdateInput{
		GalleryCopy: &GalleryCopyInput{
			Eyebrow:     galleryString("Только русский"),
			Title:       galleryString("Моя галерея | Mi galería"),
			TitleAccent: galleryString("Акцент | "),
			Lead:        galleryString("Описание | Descripción"),
		},
	}); err != nil {
		t.Fatalf("save gallery copy: %v", err)
	}

	spanish := decodePublicSettings(t, handler, "/api/settings?lang=es")
	if spanish.GalleryCopy.Title != "Mi galería" ||
		spanish.GalleryCopy.Lead != "Descripción" {
		t.Fatalf("Spanish gallery copy = %#v", spanish.GalleryCopy)
	}
	if spanish.GalleryCopy.Eyebrow != "Только русский" {
		t.Fatalf("text without separator = %q, want the original", spanish.GalleryCopy.Eyebrow)
	}
	if spanish.GalleryCopy.TitleAccent != "Акцент" {
		t.Fatalf("empty Spanish part = %q, want the Russian original", spanish.GalleryCopy.TitleAccent)
	}

	russian := decodePublicSettings(t, handler, "/api/settings?lang=ru")
	if russian.GalleryCopy.Title != "Моя галерея" ||
		russian.GalleryCopy.Lead != "Описание" ||
		russian.GalleryCopy.Eyebrow != "Только русский" ||
		russian.GalleryCopy.TitleAccent != "Акцент" {
		t.Fatalf("Russian gallery copy = %#v", russian.GalleryCopy)
	}
}

func TestResetGalleryCopyPublicDefaultsAreLocalized(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	reset := true
	if _, err := service.Update(UpdateInput{ResetGalleryCopy: &reset}); err != nil {
		t.Fatalf("reset gallery copy: %v", err)
	}

	spanish := decodePublicSettings(t, handler, "/api/settings?lang=es")
	wantSpanish := GalleryCopy{
		Eyebrow:     "Nuestros eventos",
		Title:       "Deliciosos",
		TitleAccent: "recuerdos",
		Lead: "Bodas, cumpleaños y aniversarios para los que preparamos la comida y montamos las mesas. " +
			"Elige una fotografía para verla más de cerca.",
	}
	if spanish.GalleryCopy != wantSpanish {
		t.Fatalf("Spanish default gallery copy = %#v, want %#v", spanish.GalleryCopy, wantSpanish)
	}

	russian := decodePublicSettings(t, handler, "/api/settings?lang=ru")
	wantRussian := GalleryCopy{
		Eyebrow:     "Наши мероприятия",
		Title:       "Вкусные",
		TitleAccent: "воспоминания",
		Lead: "Свадьбы, дни рождения и юбилеи, для которых мы готовили и накрывали столы. " +
			"Нажмите на фотографию, чтобы рассмотреть её крупнее.",
	}
	if russian.GalleryCopy != wantRussian {
		t.Fatalf("Russian default gallery copy = %#v, want %#v", russian.GalleryCopy, wantRussian)
	}
}

func TestAdminGalleryCopyKeepsFullBilingualString(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	full := "Моя галерея | Mi galería"
	if _, err := service.Update(UpdateInput{
		GalleryCopy: &GalleryCopyInput{Title: galleryString(full)},
	}); err != nil {
		t.Fatalf("save gallery copy: %v", err)
	}

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/admin/settings", nil)
	request.Header.Set("Accept-Language", "es-ES,es;q=0.9")
	handler.GetAdmin(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("admin settings status = %d", recorder.Code)
	}

	var value SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&value); err != nil {
		t.Fatalf("decode admin settings: %v", err)
	}
	if value.GalleryCopy.Title != full {
		t.Fatalf("admin title = %q, want the full stored string %q", value.GalleryCopy.Title, full)
	}
}

func TestUpdateHandlerResetsGalleryCopyThroughExistingEndpoint(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	if _, err := service.Update(UpdateInput{
		GalleryCopy: &GalleryCopyInput{Title: galleryString("Временный заголовок")},
	}); err != nil {
		t.Fatalf("save gallery copy: %v", err)
	}

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPut,
		"/api/admin/settings",
		strings.NewReader(`{"reset_gallery_copy":true}`),
	)
	handler.Update(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("reset status = %d, body: %s", recorder.Code, recorder.Body.String())
	}

	var updated SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&updated); err != nil {
		t.Fatalf("decode reset response: %v", err)
	}
	if updated.GalleryCopy != DefaultGalleryCopy {
		t.Fatalf("gallery copy after reset = %#v, want %#v", updated.GalleryCopy, DefaultGalleryCopy)
	}
}
