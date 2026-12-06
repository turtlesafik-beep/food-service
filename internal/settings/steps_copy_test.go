package settings

import (
	"reflect"
	"testing"
)

func TestStepsCopyDefaultsAreBilingual(t *testing.T) {
	russian := LocalizeStepsCopy(DefaultStepsCopy, LanguageRU)
	wantRussian := StepsCopy{
		Eyebrow: "Как это работает",
		Title:   "Три спокойных шага",
	}
	if russian != wantRussian {
		t.Fatalf("Russian default heading = %#v, want %#v", russian, wantRussian)
	}

	spanish := LocalizeStepsCopy(DefaultStepsCopy, LanguageES)
	wantSpanish := StepsCopy{
		Eyebrow: "Cómo funciona",
		Title:   "Tres pasos sencillos",
	}
	if spanish != wantSpanish {
		t.Fatalf("Spanish default heading = %#v, want %#v", spanish, wantSpanish)
	}
}

func TestNewInstallationUsesDefaultStepsCopy(t *testing.T) {
	service := newTestService(t)

	value, err := service.Get()
	if err != nil {
		t.Fatalf("get default settings: %v", err)
	}
	if value.StepsCopy != DefaultStepsCopy {
		t.Fatalf("default heading = %#v, want %#v", value.StepsCopy, DefaultStepsCopy)
	}
}

func TestUpdateStepsCopyLocalizesAndKeepsAdminValues(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	eyebrow := "Наш процесс | Nuestro proceso"
	title := "Как мы работаем | Cómo trabajamos"
	value, err := service.Update(UpdateInput{
		StepsCopy: &StepsCopyInput{Eyebrow: &eyebrow, Title: &title},
	})
	if err != nil {
		t.Fatalf("save steps copy: %v", err)
	}
	if value.StepsCopy.Eyebrow != eyebrow || value.StepsCopy.Title != title {
		t.Fatalf("saved heading = %#v, want bilingual values", value.StepsCopy)
	}

	spanish := decodePublicSettings(t, handler, "/api/settings?lang=es")
	if spanish.StepsCopy.Eyebrow != "Nuestro proceso" || spanish.StepsCopy.Title != "Cómo trabajamos" {
		t.Fatalf("Spanish heading = %#v", spanish.StepsCopy)
	}

	russian := decodePublicSettings(t, handler, "/api/settings?lang=ru")
	if russian.StepsCopy.Eyebrow != "Наш процесс" || russian.StepsCopy.Title != "Как мы работаем" {
		t.Fatalf("Russian heading = %#v", russian.StepsCopy)
	}
}

func TestStepsCopyFallsBackToTheOnlyFilledLanguage(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	eyebrow := "Только по-русски"
	value, err := service.Update(UpdateInput{
		StepsCopy: &StepsCopyInput{Eyebrow: &eyebrow},
	})
	if err != nil {
		t.Fatalf("save heading: %v", err)
	}
	if value.StepsCopy.Eyebrow != eyebrow {
		t.Fatalf("saved heading = %q, want %q", value.StepsCopy.Eyebrow, eyebrow)
	}

	spanish := decodePublicSettings(t, handler, "/api/settings?lang=es")
	if spanish.StepsCopy.Eyebrow != eyebrow {
		t.Fatalf("Spanish fallback = %q, want %q", spanish.StepsCopy.Eyebrow, eyebrow)
	}
	if spanish.StepsCopy.Title != LocalizeStepsCopy(DefaultStepsCopy, LanguageES).Title {
		t.Fatalf("untouched title = %q", spanish.StepsCopy.Title)
	}
}

func TestResetStepsCopyRestoresDefaults(t *testing.T) {
	service := newTestService(t)

	eyebrow := "Мой заголовок"
	if _, err := service.Update(UpdateInput{
		StepsCopy: &StepsCopyInput{Eyebrow: &eyebrow},
	}); err != nil {
		t.Fatalf("save heading: %v", err)
	}

	reset := true
	value, err := service.Update(UpdateInput{ResetStepsCopy: &reset})
	if err != nil {
		t.Fatalf("reset heading: %v", err)
	}
	if value.StepsCopy != DefaultStepsCopy {
		t.Fatalf("reset heading = %#v, want %#v", value.StepsCopy, DefaultStepsCopy)
	}
}

func TestStepsCopyCanHideElementsWithEmptyValues(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	empty := ""
	if _, err := service.Update(UpdateInput{
		StepsCopy: &StepsCopyInput{Eyebrow: &empty, Title: &empty},
	}); err != nil {
		t.Fatalf("hide heading: %v", err)
	}

	public := decodePublicSettings(t, handler, "/api/settings?lang=ru")
	if public.StepsCopy != (StepsCopy{}) {
		t.Fatalf("hidden heading = %#v, want empty values", public.StepsCopy)
	}
}

func TestParseStepsCopyFallsBackSafelyOnBrokenJSON(t *testing.T) {
	service := newTestService(t)

	if _, err := service.DB.Exec(
		`UPDATE site_settings SET steps_copy_json = 'not-json' WHERE id = 1`,
	); err != nil {
		t.Fatalf("write broken heading: %v", err)
	}

	value, err := service.Get()
	if err != nil {
		t.Fatalf("get settings with broken heading: %v", err)
	}
	if !reflect.DeepEqual(value.StepsCopy, DefaultStepsCopy) {
		t.Fatalf("broken heading fell back to %#v, want defaults", value.StepsCopy)
	}
}
