package settings

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// These strings are the exact texts that were displayed by the original
// markup, extended with the Spanish translation in the shared "Russian |
// Spanish" format. Keeping them in a test makes an accidental change to the
// protected defaults immediately visible.
func TestDefaultHeroCopyMatchesOriginalMarkup(t *testing.T) {
	want := HeroCopy{
		Eyebrow:     "Домашняя кухня · готовим с душой | Cocina casera · hecha con cariño",
		Title:       "Вкусная еда, | Comida deliciosa,",
		TitleAccent: "как дома | como en casa",
		Lead: "Спокойный домашний вкус, понятный состав и аккуратная подача. " +
			"Выберите блюда, отправьте заказ — а мы соберём для вас точный список продуктов. | " +
			"Un sabor casero y sereno, ingredientes claros y una presentación cuidada. " +
			"Elige los platos, envía tu pedido y nosotros prepararemos una lista exacta de productos para ti.",
		Point1:     "Свежие продукты | Productos frescos",
		Point2:     "Понятный состав | Ingredientes claros",
		Point3:     "Готовим под заказ | Cocinamos por encargo",
		BadgeLabel: "Сегодня | Hoy",
		BadgeText:  "Готовим под заказ | Cocinamos por encargo",
	}

	if DefaultHeroCopy != want {
		t.Fatalf("DefaultHeroCopy = %#v, want original markup texts %#v", DefaultHeroCopy, want)
	}
}

func heroString(value string) *string {
	return &value
}

func TestNewInstallationUsesOriginalHeroCopy(t *testing.T) {
	service := newTestService(t)

	value, err := service.Get()
	if err != nil {
		t.Fatalf("get default settings: %v", err)
	}
	if value.HeroCopy != DefaultHeroCopy {
		t.Fatalf("default hero copy = %#v, want %#v", value.HeroCopy, DefaultHeroCopy)
	}

	var stored string
	if err := service.DB.QueryRow(
		`SELECT hero_copy_json FROM site_settings WHERE id = 1`,
	).Scan(&stored); err != nil {
		t.Fatalf("read stored hero copy: %v", err)
	}
	if stored != "" {
		t.Fatalf("stored hero copy = %q, want empty override storage", stored)
	}
}

func TestHeroCopyOverridesPersist(t *testing.T) {
	service := newTestService(t)

	custom := HeroCopyInput{
		Eyebrow:     heroString("  Авторская кухня  "),
		Title:       heroString("Домашние блюда,"),
		TitleAccent: heroString("как у бабушки"),
		Lead:        heroString("  Новый приветственный текст.  "),
		Point1:      heroString("Свои рецепты"),
		Point2:      heroString("Честный состав"),
		Point3:      heroString("Свежая выпечка"),
		BadgeLabel:  heroString("Сегодня"),
		BadgeText:   heroString("Печём с утра"),
	}

	value, err := service.Update(UpdateInput{HeroCopy: &custom})
	if err != nil {
		t.Fatalf("save hero copy: %v", err)
	}
	if value.HeroCopy.Eyebrow != "Авторская кухня" || value.HeroCopy.Lead != "Новый приветственный текст." {
		t.Fatalf("saved hero copy = %#v, want trimmed values", value.HeroCopy)
	}

	// A fresh service reads the overrides back from SQLite.
	reopened := &Service{DB: service.DB}
	reloaded, err := reopened.Get()
	if err != nil {
		t.Fatalf("reload settings: %v", err)
	}
	if reloaded.HeroCopy.TitleAccent != "как у бабушки" ||
		reloaded.HeroCopy.Point3 != "Свежая выпечка" ||
		reloaded.HeroCopy.BadgeText != "Печём с утра" {
		t.Fatalf("reloaded hero copy = %#v", reloaded.HeroCopy)
	}
}

func TestHeroCopyOverridesDistinguishMissingFromExplicitEmpty(t *testing.T) {
	// A missing key means "use the original text".
	missing := ParseHeroCopyOverrides(`{"title":"Новый заголовок"}`)
	if missing.TitleAccent != nil {
		t.Fatalf("missing title_accent decoded as present: %#v", missing.TitleAccent)
	}
	if value := ResolveHeroCopy(missing); value.TitleAccent != DefaultHeroTitleAccent {
		t.Fatalf("missing title_accent = %q, want original %q", value.TitleAccent, DefaultHeroTitleAccent)
	}

	// An explicitly stored empty string means "hide this element".
	hidden := ParseHeroCopyOverrides(`{"title":"Новый заголовок","title_accent":""}`)
	if hidden.TitleAccent == nil || *hidden.TitleAccent != "" {
		t.Fatalf("explicit empty title_accent was lost: %#v", hidden.TitleAccent)
	}
	if value := ResolveHeroCopy(hidden); value.TitleAccent != "" {
		t.Fatalf("explicit empty title_accent = %q, want hidden", value.TitleAccent)
	}
}

func TestExplicitlyEmptyHeroFieldStaysHiddenAfterReload(t *testing.T) {
	service := newTestService(t)

	value, err := service.Update(UpdateInput{
		HeroCopy: &HeroCopyInput{TitleAccent: heroString("   ")},
	})
	if err != nil {
		t.Fatalf("hide accent: %v", err)
	}
	if value.HeroCopy.TitleAccent != "" {
		t.Fatalf("hidden accent = %q, want empty", value.HeroCopy.TitleAccent)
	}
	if value.HeroCopy.Title != DefaultHeroTitle || value.HeroCopy.Eyebrow != DefaultHeroEyebrow {
		t.Fatalf("unrelated fields did not keep their defaults: %#v", value.HeroCopy)
	}

	var stored string
	if err := service.DB.QueryRow(
		`SELECT hero_copy_json FROM site_settings WHERE id = 1`,
	).Scan(&stored); err != nil {
		t.Fatalf("read stored hero copy: %v", err)
	}
	overrides := ParseHeroCopyOverrides(stored)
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
	if reloaded.HeroCopy.TitleAccent != "" {
		t.Fatalf("reloaded accent = %q, want hidden", reloaded.HeroCopy.TitleAccent)
	}
}

func TestClearingOneHeroFieldHidesOnlyThatField(t *testing.T) {
	service := newTestService(t)

	custom := HeroCopyInput{
		Eyebrow:     heroString("Подпись сверху"),
		Title:       heroString("Первая строка"),
		TitleAccent: heroString("Вторая строка"),
		Lead:        heroString("Приветственный текст"),
		Point1:      heroString("Пункт один"),
		Point2:      heroString("Пункт два"),
		Point3:      heroString("Пункт три"),
		BadgeLabel:  heroString("Метка"),
		BadgeText:   heroString("Текст метки"),
	}
	if _, err := service.Update(UpdateInput{HeroCopy: &custom}); err != nil {
		t.Fatalf("save hero copy: %v", err)
	}

	value, err := service.Update(UpdateInput{
		HeroCopy: &HeroCopyInput{Point2: heroString("   ")},
	})
	if err != nil {
		t.Fatalf("hide point 2: %v", err)
	}

	remaining := []struct {
		name string
		got  string
		want string
	}{
		{"eyebrow", value.HeroCopy.Eyebrow, "Подпись сверху"},
		{"title", value.HeroCopy.Title, "Первая строка"},
		{"title accent", value.HeroCopy.TitleAccent, "Вторая строка"},
		{"lead", value.HeroCopy.Lead, "Приветственный текст"},
		{"point 1", value.HeroCopy.Point1, "Пункт один"},
		{"point 3", value.HeroCopy.Point3, "Пункт три"},
		{"badge label", value.HeroCopy.BadgeLabel, "Метка"},
		{"badge text", value.HeroCopy.BadgeText, "Текст метки"},
	}
	for _, field := range remaining {
		if field.got != field.want {
			t.Errorf("%s = %q, want %q", field.name, field.got, field.want)
		}
	}
	if value.HeroCopy.Point2 != "" {
		t.Fatalf("point 2 = %q, want hidden", value.HeroCopy.Point2)
	}
}

func TestClearingAllHeroFieldsHidesEverythingUntilReset(t *testing.T) {
	service := newTestService(t)

	allBlank := HeroCopyInput{
		Eyebrow:     heroString(""),
		Title:       heroString(""),
		TitleAccent: heroString(""),
		Lead:        heroString(""),
		Point1:      heroString(""),
		Point2:      heroString(""),
		Point3:      heroString(""),
		BadgeLabel:  heroString(""),
		BadgeText:   heroString(""),
	}
	value, err := service.Update(UpdateInput{HeroCopy: &allBlank})
	if err != nil {
		t.Fatalf("clear all hero copy: %v", err)
	}
	if value.HeroCopy != (HeroCopy{}) {
		t.Fatalf("all blank hero copy = %#v, want every element hidden", value.HeroCopy)
	}

	var stored string
	if err := service.DB.QueryRow(
		`SELECT hero_copy_json FROM site_settings WHERE id = 1`,
	).Scan(&stored); err != nil {
		t.Fatalf("read stored hero copy: %v", err)
	}
	if stored == "" {
		t.Fatalf("all blank hero copy was stored as defaults instead of explicit hidden fields")
	}

	reopened := &Service{DB: service.DB}
	reloaded, err := reopened.Get()
	if err != nil {
		t.Fatalf("reload settings: %v", err)
	}
	if reloaded.HeroCopy != (HeroCopy{}) {
		t.Fatalf("reloaded all blank hero copy = %#v, want hidden", reloaded.HeroCopy)
	}

	reset := true
	value, err = service.Update(UpdateInput{ResetHeroCopy: &reset})
	if err != nil {
		t.Fatalf("reset hero copy: %v", err)
	}
	if value.HeroCopy != DefaultHeroCopy {
		t.Fatalf("hero copy after reset = %#v, want all nine originals", value.HeroCopy)
	}
}

func TestTitleLinesHideIndependently(t *testing.T) {
	service := newTestService(t)

	// Only the accent line is shown.
	value, err := service.Update(UpdateInput{
		HeroCopy: &HeroCopyInput{Title: heroString(""), TitleAccent: heroString("Только акцент")},
	})
	if err != nil {
		t.Fatalf("hide title: %v", err)
	}
	if value.HeroCopy.Title != "" || value.HeroCopy.TitleAccent != "Только акцент" {
		t.Fatalf("title-only accent state = %#v", value.HeroCopy)
	}

	// Only the main title line is shown.
	value, err = service.Update(UpdateInput{
		HeroCopy: &HeroCopyInput{Title: heroString("Только заголовок"), TitleAccent: heroString("")},
	})
	if err != nil {
		t.Fatalf("hide accent: %v", err)
	}
	if value.HeroCopy.Title != "Только заголовок" || value.HeroCopy.TitleAccent != "" {
		t.Fatalf("accent-only hidden state = %#v", value.HeroCopy)
	}

	// Both lines are hidden.
	value, err = service.Update(UpdateInput{
		HeroCopy: &HeroCopyInput{Title: heroString(""), TitleAccent: heroString("")},
	})
	if err != nil {
		t.Fatalf("hide both title lines: %v", err)
	}
	if value.HeroCopy.Title != "" || value.HeroCopy.TitleAccent != "" {
		t.Fatalf("both title lines = %#v, want hidden", value.HeroCopy)
	}

	// A reload keeps every title decision.
	reopened := &Service{DB: service.DB}
	reloaded, err := reopened.Get()
	if err != nil {
		t.Fatalf("reload settings: %v", err)
	}
	if reloaded.HeroCopy.Title != "" || reloaded.HeroCopy.TitleAccent != "" {
		t.Fatalf("reloaded title lines = %#v, want hidden", reloaded.HeroCopy)
	}
}

func TestResetHeroCopyReturnsDefaultsAndClearsOnlyOverrides(t *testing.T) {
	service := newTestService(t)

	custom := HeroCopyInput{
		Title:      heroString("Другой заголовок"),
		BadgeText:  heroString("Другая подпись"),
		Eyebrow:    heroString("Другая подпись сверху"),
		Point1:     heroString("Другое преимущество"),
		BadgeLabel: heroString("Завтра"),
	}
	if _, err := service.Update(UpdateInput{HeroCopy: &custom}); err != nil {
		t.Fatalf("save hero copy: %v", err)
	}
	if _, err := service.Update(UpdateInput{
		HeroCopy: &HeroCopyInput{TitleAccent: heroString("")},
	}); err != nil {
		t.Fatalf("hide accent before reset: %v", err)
	}

	reset := true
	value, err := service.Update(UpdateInput{ResetHeroCopy: &reset})
	if err != nil {
		t.Fatalf("reset hero copy: %v", err)
	}
	if value.HeroCopy != DefaultHeroCopy {
		t.Fatalf("hero copy after reset = %#v, want %#v", value.HeroCopy, DefaultHeroCopy)
	}
	if DefaultHeroCopy.Title != DefaultHeroTitle {
		t.Fatalf("reset modified the protected defaults: %#v", DefaultHeroCopy)
	}

	var stored string
	if err := service.DB.QueryRow(
		`SELECT hero_copy_json FROM site_settings WHERE id = 1`,
	).Scan(&stored); err != nil {
		t.Fatalf("read stored hero copy: %v", err)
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
}

func TestCorruptHeroCopyJSONFallsBackToDefaults(t *testing.T) {
	service := newTestService(t)

	for _, raw := range []string{
		`{not-json`,
		`{"title":"` + strings.Repeat("x", MaxHeroCopyFieldLength+1) + `"}`,
	} {
		if _, err := service.DB.Exec(
			`UPDATE site_settings SET hero_copy_json = ? WHERE id = 1`,
			raw,
		); err != nil {
			t.Fatalf("store corrupt hero copy: %v", err)
		}

		value, err := service.Get()
		if err != nil {
			t.Fatalf("get with corrupt hero copy: %v", err)
		}
		if value.HeroCopy != DefaultHeroCopy {
			t.Fatalf("corrupt hero copy produced %#v, want defaults", value.HeroCopy)
		}
	}

	// Saving new values repairs the stored JSON.
	value, err := service.Update(UpdateInput{
		HeroCopy: &HeroCopyInput{Title: heroString("Исправленный заголовок")},
	})
	if err != nil {
		t.Fatalf("repair hero copy: %v", err)
	}
	if value.HeroCopy.Title != "Исправленный заголовок" {
		t.Fatalf("repaired title = %q", value.HeroCopy.Title)
	}
}

func TestHeroCopyRejectsOversizedText(t *testing.T) {
	service := newTestService(t)

	tooLong := strings.Repeat("я", MaxHeroCopyFieldLength+1)
	_, err := service.Update(UpdateInput{
		HeroCopy: &HeroCopyInput{Lead: heroString(tooLong)},
	})
	if !errors.Is(err, ErrHeroTextTooLong) {
		t.Fatalf("oversized hero copy error = %v, want ErrHeroTextTooLong", err)
	}

	value, err := service.Get()
	if err != nil {
		t.Fatalf("get settings: %v", err)
	}
	if value.HeroCopy != DefaultHeroCopy {
		t.Fatalf("oversized update stored values: %#v", value.HeroCopy)
	}
}

func TestPublicHandlerReturnsEffectiveHeroCopy(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}
	russianDefaults := LocalizeHeroCopy(DefaultHeroCopy, LanguageRU)

	recorder := httptest.NewRecorder()
	handler.GetPublic(recorder, httptest.NewRequest(http.MethodGet, "/api/settings", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("public settings status = %d", recorder.Code)
	}

	var initial SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&initial); err != nil {
		t.Fatalf("decode public settings: %v", err)
	}
	if initial.HeroCopy != russianDefaults {
		t.Fatalf("public hero copy = %#v, want Russian defaults %#v", initial.HeroCopy, russianDefaults)
	}

	if _, err := service.Update(UpdateInput{
		HeroCopy: &HeroCopyInput{
			Title:     heroString("Новый заголовок"),
			BadgeText: heroString("Новая подпись"),
		},
	}); err != nil {
		t.Fatalf("save hero copy: %v", err)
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
	if updated.HeroCopy.Title != "Новый заголовок" || updated.HeroCopy.BadgeText != "Новая подпись" {
		t.Fatalf("public hero copy after update = %#v", updated.HeroCopy)
	}
	if updated.HeroCopy.Point1 != russianDefaults.Point1 || updated.HeroCopy.Lead != russianDefaults.Lead {
		t.Fatalf("omitted fields did not fall back to defaults: %#v", updated.HeroCopy)
	}

	// The public API exposes an explicitly hidden field as an empty string so
	// the storefront can omit that element entirely.
	if _, err := service.Update(UpdateInput{
		HeroCopy: &HeroCopyInput{TitleAccent: heroString("")},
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
	if hidden.HeroCopy.TitleAccent != "" {
		t.Fatalf("public title accent = %q, want hidden", hidden.HeroCopy.TitleAccent)
	}
	if hidden.HeroCopy.Title != "Новый заголовок" {
		t.Fatalf("public main title = %q, want the saved value", hidden.HeroCopy.Title)
	}
}

func TestUpdateHandlerResetsHeroCopyThroughExistingEndpoint(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	if _, err := service.Update(UpdateInput{
		HeroCopy: &HeroCopyInput{Title: heroString("Временный заголовок")},
	}); err != nil {
		t.Fatalf("save hero copy: %v", err)
	}

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPut,
		"/api/admin/settings",
		strings.NewReader(`{"reset_hero_copy":true}`),
	)
	handler.Update(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("reset status = %d, body: %s", recorder.Code, recorder.Body.String())
	}

	var updated SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&updated); err != nil {
		t.Fatalf("decode reset response: %v", err)
	}
	if updated.HeroCopy != DefaultHeroCopy {
		t.Fatalf("hero copy after reset = %#v, want %#v", updated.HeroCopy, DefaultHeroCopy)
	}
}
