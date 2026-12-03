package settings

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func coverageString(value string) *string {
	return &value
}

func TestDefaultCoverageCopyIsBilingual(t *testing.T) {
	spanish := LocalizeCoverageCopy(DefaultCoverageCopy, LanguageES)
	if spanish.Eyebrow != "Zonas de cobertura" {
		t.Fatalf("Spanish eyebrow = %q", spanish.Eyebrow)
	}
	if spanish.Title != "Trabajamos en estas zonas" {
		t.Fatalf("Spanish title = %q", spanish.Title)
	}
	if !strings.Contains(spanish.Lead, "Buenos Aires") || strings.Contains(spanish.Lead, "|") {
		t.Fatalf("Spanish lead = %q", spanish.Lead)
	}
	if !strings.Contains(spanish.OutsideNote, "fuera de la zona de cobertura") {
		t.Fatalf("Spanish outside note = %q", spanish.OutsideNote)
	}

	russian := LocalizeCoverageCopy(DefaultCoverageCopy, LanguageRU)
	if russian.Eyebrow != "Зоны работы" || russian.Title != "Мы работаем в этих районах" {
		t.Fatalf("Russian coverage copy = %#v", russian)
	}
	if strings.Contains(russian.Lead, "|") || strings.Contains(russian.OutsideNote, "|") {
		t.Fatalf("Russian copy kept the bilingual separator: %#v", russian)
	}
}

func TestCoverageCopyOverridesPersist(t *testing.T) {
	service := newTestService(t)

	custom := CoverageCopyInput{
		Eyebrow:     coverageString("  Наши районы  "),
		Title:       coverageString("Доставляем сюда"),
		Lead:        coverageString("  Новый вступительный текст.  "),
		OutsideNote: coverageString("Уточните доставку по телефону."),
	}

	value, err := service.Update(UpdateInput{CoverageCopy: &custom})
	if err != nil {
		t.Fatalf("save coverage copy: %v", err)
	}
	if value.CoverageCopy.Eyebrow != "Наши районы" || value.CoverageCopy.Lead != "Новый вступительный текст." {
		t.Fatalf("saved coverage copy = %#v, want trimmed values", value.CoverageCopy)
	}

	reopened := &Service{DB: service.DB}
	reloaded, err := reopened.Get()
	if err != nil {
		t.Fatalf("reload settings: %v", err)
	}
	if reloaded.CoverageCopy != value.CoverageCopy {
		t.Fatalf("reloaded coverage copy = %#v, want %#v", reloaded.CoverageCopy, value.CoverageCopy)
	}
}

func TestCoverageCopyDistinguishesMissingFromExplicitEmpty(t *testing.T) {
	missing := ParseCoverageCopyOverrides(`{"title":"Новый заголовок"}`)
	if missing.Lead != nil {
		t.Fatalf("missing lead decoded as present: %#v", missing.Lead)
	}
	if value := ResolveCoverageCopy(missing); value.Lead != DefaultCoverageLead {
		t.Fatalf("missing lead = %q, want the original text", value.Lead)
	}

	hidden := ParseCoverageCopyOverrides(`{"title":"Новый заголовок","lead":""}`)
	if hidden.Lead == nil || *hidden.Lead != "" {
		t.Fatalf("explicit empty lead was lost: %#v", hidden.Lead)
	}
	if value := ResolveCoverageCopy(hidden); value.Lead != "" {
		t.Fatalf("explicit empty lead = %q, want hidden", value.Lead)
	}
}

func TestResetCoverageCopyReturnsDefaults(t *testing.T) {
	service := newTestService(t)

	if _, err := service.Update(UpdateInput{
		CoverageCopy: &CoverageCopyInput{Title: coverageString("Временный заголовок")},
	}); err != nil {
		t.Fatalf("save coverage copy: %v", err)
	}

	reset := true
	value, err := service.Update(UpdateInput{ResetCoverageCopy: &reset})
	if err != nil {
		t.Fatalf("reset coverage copy: %v", err)
	}
	if value.CoverageCopy != DefaultCoverageCopy {
		t.Fatalf("coverage copy after reset = %#v, want %#v", value.CoverageCopy, DefaultCoverageCopy)
	}

	var stored string
	if err := service.DB.QueryRow(
		`SELECT coverage_copy_json FROM site_settings WHERE id = 1`,
	).Scan(&stored); err != nil {
		t.Fatalf("read stored coverage copy: %v", err)
	}
	if stored != "" {
		t.Fatalf("stored coverage copy = %q, want empty overrides", stored)
	}
}

func TestCoverageCopyRejectsOversizedText(t *testing.T) {
	service := newTestService(t)

	_, err := service.Update(UpdateInput{
		CoverageCopy: &CoverageCopyInput{
			Lead: coverageString(strings.Repeat("я", MaxCoverageCopyFieldLength+1)),
		},
	})
	if !errors.Is(err, ErrCoverageTextTooLong) {
		t.Fatalf("oversized coverage copy error = %v, want ErrCoverageTextTooLong", err)
	}

	value, err := service.Get()
	if err != nil {
		t.Fatalf("get settings: %v", err)
	}
	if value.CoverageCopy != DefaultCoverageCopy {
		t.Fatalf("oversized update stored values: %#v", value.CoverageCopy)
	}
}

func TestPublicHandlerLocalizesCoverageCopy(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	if _, err := service.Update(UpdateInput{
		CoverageCopy: &CoverageCopyInput{
			Eyebrow:     coverageString("Только русский"),
			Title:       coverageString("Мои районы | Mis barrios"),
			Lead:        coverageString("Описание | Descripción"),
			OutsideNote: coverageString("Примечание | Nota"),
		},
	}); err != nil {
		t.Fatalf("save coverage copy: %v", err)
	}

	spanish := decodePublicSettings(t, handler, "/api/settings?lang=es")
	if spanish.CoverageCopy.Title != "Mis barrios" ||
		spanish.CoverageCopy.Lead != "Descripción" ||
		spanish.CoverageCopy.OutsideNote != "Nota" {
		t.Fatalf("Spanish coverage copy = %#v", spanish.CoverageCopy)
	}
	if spanish.CoverageCopy.Eyebrow != "Только русский" {
		t.Fatalf("text without separator = %q, want the original", spanish.CoverageCopy.Eyebrow)
	}

	russian := decodePublicSettings(t, handler, "/api/settings?lang=ru")
	if russian.CoverageCopy.Title != "Мои районы" ||
		russian.CoverageCopy.Lead != "Описание" ||
		russian.CoverageCopy.OutsideNote != "Примечание" ||
		russian.CoverageCopy.Eyebrow != "Только русский" {
		t.Fatalf("Russian coverage copy = %#v", russian.CoverageCopy)
	}
}

func TestAdminCoverageCopyKeepsFullBilingualString(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	full := "Русский заголовок | Título en español"
	if _, err := service.Update(UpdateInput{
		CoverageCopy: &CoverageCopyInput{Title: coverageString(full)},
	}); err != nil {
		t.Fatalf("save coverage copy: %v", err)
	}

	recorder := httptest.NewRecorder()
	handler.GetAdmin(recorder, httptest.NewRequest(http.MethodGet, "/api/admin/settings", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("admin settings status = %d", recorder.Code)
	}

	var value SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&value); err != nil {
		t.Fatalf("decode admin settings: %v", err)
	}
	if value.CoverageCopy.Title != full {
		t.Fatalf("admin title = %q, want the full stored string %q", value.CoverageCopy.Title, full)
	}
}
