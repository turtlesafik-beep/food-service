package settings

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNormalizeLanguage(t *testing.T) {
	cases := map[string]string{
		"":        LanguageRU,
		"ru":      LanguageRU,
		"ru-RU":   LanguageRU,
		"es":      LanguageES,
		"es-AR":   LanguageES,
		"es_MX":   LanguageES,
		" ES ":    LanguageES,
		"en-US":   LanguageRU,
		"fr":      LanguageRU,
		"español": LanguageRU,
	}

	for input, want := range cases {
		if got := NormalizeLanguage(input); got != want {
			t.Errorf("NormalizeLanguage(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestRequestLanguageUsesQueryThenAcceptLanguage(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/settings?lang=es", nil)
	request.Header.Set("Accept-Language", "ru-RU,ru;q=0.9")
	if got := RequestLanguage(request); got != LanguageES {
		t.Errorf("explicit lang = %q, want %q", got, LanguageES)
	}

	request = httptest.NewRequest(http.MethodGet, "/api/settings", nil)
	request.Header.Set("Accept-Language", "es-AR,es;q=0.9,en;q=0.8")
	if got := RequestLanguage(request); got != LanguageES {
		t.Errorf("Spanish Accept-Language = %q, want %q", got, LanguageES)
	}

	request = httptest.NewRequest(http.MethodGet, "/api/settings", nil)
	request.Header.Set("Accept-Language", "en-US,en;q=0.9,es;q=0.8")
	if got := RequestLanguage(request); got != LanguageRU {
		t.Errorf("non-Spanish primary Accept-Language = %q, want %q", got, LanguageRU)
	}

	request = httptest.NewRequest(http.MethodGet, "/api/settings", nil)
	if got := RequestLanguage(request); got != LanguageRU {
		t.Errorf("missing Accept-Language = %q, want %q", got, LanguageRU)
	}
}

func TestLocalizeTextRules(t *testing.T) {
	cases := []struct {
		name  string
		value string
		lang  string
		want  string
	}{
		{"russian left part", "Десерты | Postres", LanguageRU, "Десерты"},
		{"spanish right part", "Десерты | Postres", LanguageES, "Postres"},
		{"empty spanish falls back", "Напитки |", LanguageES, "Напитки"},
		{"missing separator russian", "Закуски", LanguageRU, "Закуски"},
		{"missing separator spanish", "Закуски", LanguageES, "Закуски"},
		{"split only on first separator", "Русский | Uno | Dos", LanguageES, "Uno | Dos"},
		{"split only on first separator russian", "Русский | Uno | Dos", LanguageRU, "Русский"},
		{"trims both parts", "  Основные блюда  |  Platos principales  ", LanguageES, "Platos principales"},
		{"empty field stays empty", "", LanguageRU, ""},
		{"empty field stays empty spanish", "", LanguageES, ""},
	}

	for _, test := range cases {
		got := LocalizeText(test.value, test.lang)
		if got != test.want {
			t.Errorf("%s: %q -> %q, want %q", test.name, test.value, got, test.want)
		}
	}
}

func TestLocalizeHeroFieldRules(t *testing.T) {
	cases := []struct {
		name  string
		value string
		lang  string
		want  string
	}{
		{"russian left part", "Русский | Español", LanguageRU, "Русский"},
		{"spanish right part", "Русский | Español", LanguageES, "Español"},
		{"empty spanish falls back", "Русский |   ", LanguageES, "Русский"},
		{"missing separator keeps both", "Только русский", LanguageRU, "Только русский"},
		{"missing separator spanish", "Только русский", LanguageES, "Только русский"},
		{"split only on first separator", "Русский | Uno | Dos", LanguageES, "Uno | Dos"},
		{"split only on first separator russian", "Русский | Uno | Dos", LanguageRU, "Русский"},
		{"empty field stays hidden", "", LanguageRU, ""},
		{"empty field stays hidden spanish", "", LanguageES, ""},
	}

	for _, test := range cases {
		got := localizeHeroField(test.value, test.lang, "default ru", "default es")
		if got != test.want {
			t.Errorf("%s: %q -> %q, want %q", test.name, test.value, got, test.want)
		}
	}
}

func TestLocalizeHeroCopyTranslatesBuiltInDefaults(t *testing.T) {
	got := LocalizeHeroCopy(DefaultHeroCopy, LanguageES)
	if got != heroCopySpanish {
		t.Fatalf("Spanish defaults = %#v, want %#v", got, heroCopySpanish)
	}

	// The Russian output keeps every original text unchanged.
	wantRussian := HeroCopy{
		Eyebrow:     "Домашняя кухня · готовим с душой",
		Title:       "Вкусная еда,",
		TitleAccent: "как дома",
		Lead: "Спокойный домашний вкус, понятный состав и аккуратная подача. " +
			"Выберите блюда, отправьте заказ — а мы соберём для вас точный список продуктов.",
		Point1:     "Свежие продукты",
		Point2:     "Понятный состав",
		Point3:     "Готовим под заказ",
		BadgeLabel: "Сегодня",
		BadgeText:  "Готовим под заказ",
	}
	if got := LocalizeHeroCopy(DefaultHeroCopy, LanguageRU); got != wantRussian {
		t.Fatalf("Russian defaults = %#v, want %#v", got, wantRussian)
	}
}

func TestResetHeroCopyRestoresBilingualDefaultsAndLocalizesBothLanguages(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	reset := true
	value, err := service.Update(UpdateInput{ResetHeroCopy: &reset})
	if err != nil {
		t.Fatalf("reset hero copy: %v", err)
	}
	if value.HeroCopy != DefaultHeroCopy {
		t.Fatalf("hero copy after reset = %#v, want %#v", value.HeroCopy, DefaultHeroCopy)
	}

	// Every restored built-in text keeps the full "Russian | Spanish" form.
	for name, field := range map[string]string{
		"eyebrow":      value.HeroCopy.Eyebrow,
		"title":        value.HeroCopy.Title,
		"title accent": value.HeroCopy.TitleAccent,
		"lead":         value.HeroCopy.Lead,
		"point 1":      value.HeroCopy.Point1,
		"point 2":      value.HeroCopy.Point2,
		"point 3":      value.HeroCopy.Point3,
		"badge label":  value.HeroCopy.BadgeLabel,
		"badge text":   value.HeroCopy.BadgeText,
	} {
		if !strings.Contains(field, " | ") {
			t.Errorf("%s after reset = %q, want a bilingual value", name, field)
		}
	}

	spanish := decodePublicSettings(t, handler, "/api/settings?lang=es")
	if spanish.HeroCopy != heroCopySpanish {
		t.Fatalf("Spanish defaults after reset = %#v, want %#v", spanish.HeroCopy, heroCopySpanish)
	}

	russian := decodePublicSettings(t, handler, "/api/settings?lang=ru")
	if want := LocalizeHeroCopy(DefaultHeroCopy, LanguageRU); russian.HeroCopy != want {
		t.Fatalf("Russian defaults after reset = %#v, want %#v", russian.HeroCopy, want)
	}

	// A later custom value does not consume the originals: resetting again
	// restores the exact same bilingual texts.
	if _, err := service.Update(UpdateInput{
		HeroCopy: &HeroCopyInput{Title: heroString("Временный заголовок")},
	}); err != nil {
		t.Fatalf("save temporary hero copy: %v", err)
	}
	value, err = service.Update(UpdateInput{ResetHeroCopy: &reset})
	if err != nil {
		t.Fatalf("reset hero copy again: %v", err)
	}
	if value.HeroCopy != DefaultHeroCopy {
		t.Fatalf("hero copy after second reset = %#v, want %#v", value.HeroCopy, DefaultHeroCopy)
	}
}

func TestPublicHandlerLocalizesOnlyWelcomeCopy(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	if _, err := service.Update(UpdateInput{
		HeroCopy: &HeroCopyInput{
			Title: heroString("Заголовок | Título"),
			Lead:  heroString("Описание | Descripción"),
		},
	}); err != nil {
		t.Fatalf("save hero copy: %v", err)
	}

	spanish := decodePublicSettings(t, handler, "/api/settings?lang=es")
	if spanish.HeroCopy.Title != "Título" || spanish.HeroCopy.Lead != "Descripción" {
		t.Fatalf("Spanish hero copy = %#v", spanish.HeroCopy)
	}
	// Fields without an administrator override use the Spanish built-in texts.
	if spanish.HeroCopy.Point1 != heroCopySpanish.Point1 {
		t.Fatalf("Spanish default point = %q, want %q", spanish.HeroCopy.Point1, heroCopySpanish.Point1)
	}

	russian := decodePublicSettings(t, handler, "/api/settings?lang=ru")
	if russian.HeroCopy.Title != "Заголовок" || russian.HeroCopy.Lead != "Описание" {
		t.Fatalf("Russian hero copy = %#v", russian.HeroCopy)
	}
	if russian.HeroCopy.Point1 != LocalizeText(DefaultHeroPoint1, LanguageRU) {
		t.Fatalf("Russian default point = %q, want %q", russian.HeroCopy.Point1, LocalizeText(DefaultHeroPoint1, LanguageRU))
	}
}

func TestAdminSettingsKeepFullBilingualStrings(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	full := "Русский текст | Texto en español"
	if _, err := service.Update(UpdateInput{
		HeroCopy: &HeroCopyInput{Title: heroString(full)},
	}); err != nil {
		t.Fatalf("save hero copy: %v", err)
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
	if value.HeroCopy.Title != full {
		t.Fatalf("admin title = %q, want the full stored string %q", value.HeroCopy.Title, full)
	}
}

func TestUpdateHandlerReturnsFullBilingualString(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	full := "Русский заголовок | Título en español"
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPut,
		"/api/admin/settings",
		strings.NewReader(`{"hero_copy":{"title":"`+full+`"}}`),
	)
	handler.Update(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("update status = %d, body: %s", recorder.Code, recorder.Body.String())
	}

	var saved SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&saved); err != nil {
		t.Fatalf("decode update response: %v", err)
	}
	if saved.HeroCopy.Title != full {
		t.Fatalf("update response title = %q, want the full string %q", saved.HeroCopy.Title, full)
	}

	spanish := decodePublicSettings(t, handler, "/api/settings?lang=es")
	if spanish.HeroCopy.Title != "Título en español" {
		t.Fatalf("Spanish public title = %q, want the right part", spanish.HeroCopy.Title)
	}
}

func TestPublicHandlerFallsBackToRussianText(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	if _, err := service.Update(UpdateInput{
		HeroCopy: &HeroCopyInput{
			Title:       heroString("Только русский |"),
			TitleAccent: heroString("Без разделителя"),
		},
	}); err != nil {
		t.Fatalf("save hero copy: %v", err)
	}

	spanish := decodePublicSettings(t, handler, "/api/settings?lang=es")
	if spanish.HeroCopy.Title != "Только русский" {
		t.Fatalf("empty Spanish part = %q, want the Russian original", spanish.HeroCopy.Title)
	}
	if spanish.HeroCopy.TitleAccent != "Без разделителя" {
		t.Fatalf("text without separator = %q, want the original", spanish.HeroCopy.TitleAccent)
	}
}

func TestPublicHandlerUsesAcceptLanguageWithoutQuery(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	request := httptest.NewRequest(http.MethodGet, "/api/settings", nil)
	request.Header.Set("Accept-Language", "es-ES,es;q=0.9")
	recorder := httptest.NewRecorder()
	handler.GetPublic(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("public settings status = %d", recorder.Code)
	}
	if got := recorder.Header().Get("Vary"); got != "Accept-Language" {
		t.Errorf("Vary = %q, want Accept-Language", got)
	}

	var value SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&value); err != nil {
		t.Fatalf("decode public settings: %v", err)
	}
	if value.HeroCopy.Title != heroCopySpanish.Title {
		t.Fatalf("Accept-Language Spanish title = %q, want %q", value.HeroCopy.Title, heroCopySpanish.Title)
	}
}

func decodePublicSettings(t *testing.T, handler *Handler, target string) SiteSettings {
	t.Helper()

	recorder := httptest.NewRecorder()
	handler.GetPublic(recorder, httptest.NewRequest(http.MethodGet, target, nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("public settings status = %d", recorder.Code)
	}

	var value SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&value); err != nil {
		t.Fatalf("decode public settings: %v", err)
	}
	return value
}
