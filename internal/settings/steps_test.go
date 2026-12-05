package settings

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestDefaultStepsMatchOriginalMarkup(t *testing.T) {
	if len(DefaultSteps) != 3 {
		t.Fatalf("default step count = %d, want 3", len(DefaultSteps))
	}

	russian := LocalizeSteps(DefaultSteps, LanguageRU)
	wantRussian := []Step{
		{
			Title:       "Выберите блюда",
			Description: "Откройте меню, посмотрите состав и добавьте подходящие позиции в корзину.",
		},
		{
			Title:       "Отправьте заказ",
			Description: "Укажите имя и телефон. Мы проверим актуальные цены и состав на сервере.",
		},
		{
			Title:       "Получите список",
			Description: "По ссылке откроется ваш заказ с точным списком продуктов и итоговой суммой.",
		},
	}
	if !reflect.DeepEqual(russian, wantRussian) {
		t.Fatalf("Russian default steps = %#v, want %#v", russian, wantRussian)
	}

	spanish := LocalizeSteps(DefaultSteps, LanguageES)
	wantSpanish := []Step{
		{
			Title:       "Elegí los platos",
			Description: "Abrí el menú, revisá los ingredientes y agregá los platos que quieras al carrito.",
		},
		{
			Title:       "Enviá el pedido",
			Description: "Indicá tu nombre y teléfono. Verificaremos los precios y el contenido actual del pedido en el servidor.",
		},
		{
			Title:       "Recibí la lista",
			Description: "El enlace abrirá tu pedido con la lista exacta de productos y el monto total.",
		},
	}
	if !reflect.DeepEqual(spanish, wantSpanish) {
		t.Fatalf("Spanish default steps = %#v, want %#v", spanish, wantSpanish)
	}
}

func TestNewInstallationUsesDefaultSteps(t *testing.T) {
	service := newTestService(t)

	value, err := service.Get()
	if err != nil {
		t.Fatalf("get default settings: %v", err)
	}
	if !equalSteps(value.Steps, DefaultSteps) {
		t.Fatalf("default steps = %#v, want %#v", value.Steps, DefaultSteps)
	}
	if value.stepsConfigured {
		t.Fatal("default steps must not be marked as administrator-configured")
	}
}

func TestPublicHandlerLocalizesDefaultSteps(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	spanish := decodePublicSettings(t, handler, "/api/settings?lang=es")
	if want := LocalizeSteps(DefaultSteps, LanguageES); !reflect.DeepEqual(spanish.Steps, want) {
		t.Fatalf("Spanish steps = %#v, want %#v", spanish.Steps, want)
	}

	russian := decodePublicSettings(t, handler, "/api/settings?lang=ru")
	if want := LocalizeSteps(DefaultSteps, LanguageRU); !reflect.DeepEqual(russian.Steps, want) {
		t.Fatalf("Russian steps = %#v, want %#v", russian.Steps, want)
	}
}

func TestUpdateSavesStepsInOrderAndKeepsOtherSettings(t *testing.T) {
	service := newTestService(t)

	steps := []Step{
		{Title: "Первый шаг | Primer paso", Description: "Первое описание | Primera descripción"},
		{Title: "Второй шаг | Segundo paso", Description: "Только русский текст"},
		{Title: "Третий шаг | Tercer paso", Description: "Третье описание | Tercera descripción"},
	}
	value, err := service.Update(UpdateInput{Steps: &steps})
	if err != nil {
		t.Fatalf("save steps: %v", err)
	}
	if !reflect.DeepEqual(value.Steps, steps) {
		t.Fatalf("saved steps = %#v, want %#v", value.Steps, steps)
	}
	if !value.stepsConfigured {
		t.Fatal("saved steps should be marked as administrator-configured")
	}
	if value.BrandName != DefaultBrandName || !value.ShowPrices {
		t.Fatalf("other settings changed by steps update: %#v", value)
	}

	handler := &Handler{Service: service}
	spanish := decodePublicSettings(t, handler, "/api/settings?lang=es")
	if spanish.Steps[1].Description != "Только русский текст" {
		t.Fatalf("missing Spanish translation = %q, want the Russian fallback", spanish.Steps[1].Description)
	}
	if spanish.Steps[0].Title != "Primer paso" || spanish.Steps[2].Description != "Tercera descripción" {
		t.Fatalf("Spanish steps = %#v", spanish.Steps)
	}

	russian := decodePublicSettings(t, handler, "/api/settings?lang=ru")
	if russian.Steps[0].Title != "Первый шаг" || russian.Steps[1].Description != "Только русский текст" {
		t.Fatalf("Russian steps = %#v", russian.Steps)
	}
}

func TestStepsAllowOneToFiveItems(t *testing.T) {
	service := newTestService(t)

	for count := 1; count <= MaxSteps; count++ {
		steps := make([]Step, 0, count)
		for index := 0; index < count; index++ {
			steps = append(steps, Step{
				Title:       "Шаг | Paso",
				Description: "Описание | Descripción",
			})
		}
		value, err := service.Update(UpdateInput{Steps: &steps})
		if err != nil {
			t.Fatalf("save %d steps: %v", count, err)
		}
		if len(value.Steps) != count {
			t.Fatalf("saved %d steps, got %d", count, len(value.Steps))
		}
	}

	empty := []Step{}
	if _, err := service.Update(UpdateInput{Steps: &empty}); err == nil {
		t.Fatal("saving zero steps should fail")
	}

	tooMany := make([]Step, MaxSteps+1)
	for index := range tooMany {
		tooMany[index] = Step{Title: "Шаг", Description: "Описание"}
	}
	if _, err := service.Update(UpdateInput{Steps: &tooMany}); err == nil {
		t.Fatal("saving more than five steps should fail")
	}
}

func TestStepsEditorBlanksAreDroppedButOneStepRemains(t *testing.T) {
	service := newTestService(t)

	steps := []Step{
		{Title: "  Первый шаг  ", Description: "  Описание  "},
		{Title: "   ", Description: ""},
	}
	value, err := service.Update(UpdateInput{Steps: &steps})
	if err != nil {
		t.Fatalf("save steps with blank row: %v", err)
	}
	if len(value.Steps) != 1 {
		t.Fatalf("saved steps = %#v, want one non-empty step", value.Steps)
	}
	if value.Steps[0].Title != "Первый шаг" || value.Steps[0].Description != "Описание" {
		t.Fatalf("normalized step = %#v", value.Steps[0])
	}

	allBlank := []Step{{Title: "  ", Description: "  "}}
	if _, err := service.Update(UpdateInput{Steps: &allBlank}); err == nil {
		t.Fatal("saving only blank steps should fail")
	}
}

func TestPublicHandlerUsesPriceFreeDefaultStepsWhenPricesHidden(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	showPrices := false
	if _, err := service.Update(UpdateInput{ShowPrices: &showPrices}); err != nil {
		t.Fatalf("hide prices: %v", err)
	}

	spanish := decodePublicSettings(t, handler, "/api/settings?lang=es")
	if want := LocalizeSteps(DefaultStepsNoPrices, LanguageES); !reflect.DeepEqual(spanish.Steps, want) {
		t.Fatalf("price-free Spanish steps = %#v, want %#v", spanish.Steps, want)
	}

	// Administrator steps are always used as saved, regardless of the price
	// visibility switch.
	steps := []Step{{Title: "Мой шаг | Mi paso", Description: "Моё описание | Mi descripción"}}
	if _, err := service.Update(UpdateInput{Steps: &steps}); err != nil {
		t.Fatalf("save custom steps: %v", err)
	}
	spanish = decodePublicSettings(t, handler, "/api/settings?lang=es")
	if !reflect.DeepEqual(spanish.Steps, []Step{{Title: "Mi paso", Description: "Mi descripción"}}) {
		t.Fatalf("custom steps with hidden prices = %#v", spanish.Steps)
	}
}

func TestAdminSettingsKeepBilingualSteps(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	steps := []Step{{Title: "Русский | Español", Description: "Описание | Descripción"}}
	if _, err := service.Update(UpdateInput{Steps: &steps}); err != nil {
		t.Fatalf("save steps: %v", err)
	}

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/admin/settings", nil)
	handler.GetAdmin(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("admin settings status = %d", recorder.Code)
	}

	var value SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&value); err != nil {
		t.Fatalf("decode admin settings: %v", err)
	}
	if len(value.Steps) != 1 || value.Steps[0] != steps[0] {
		t.Fatalf("admin steps = %#v, want the full bilingual values", value.Steps)
	}
}

func TestUpdateHandlerRejectsInvalidSteps(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPut,
		"/api/admin/settings",
		strings.NewReader(`{"steps":[]}`),
	)
	handler.Update(recorder, request)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("empty steps status = %d, want 400", recorder.Code)
	}

	tooMany := `{"steps":[` +
		`{"title":"1","description":"1"},` +
		`{"title":"2","description":"2"},` +
		`{"title":"3","description":"3"},` +
		`{"title":"4","description":"4"},` +
		`{"title":"5","description":"5"},` +
		`{"title":"6","description":"6"}]}`
	recorder = httptest.NewRecorder()
	request = httptest.NewRequest(
		http.MethodPut,
		"/api/admin/settings",
		strings.NewReader(tooMany),
	)
	handler.Update(recorder, request)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("too many steps status = %d, want 400", recorder.Code)
	}
}

func TestParseStepsFallsBackSafelyOnBrokenJSON(t *testing.T) {
	service := newTestService(t)

	if _, err := service.DB.Exec(
		`UPDATE site_settings SET steps_json = 'not-json' WHERE id = 1`,
	); err != nil {
		t.Fatalf("write broken steps: %v", err)
	}

	value, err := service.Get()
	if err != nil {
		t.Fatalf("get settings with broken steps: %v", err)
	}
	if !equalSteps(value.Steps, DefaultSteps) {
		t.Fatalf("broken steps fell back to %#v, want defaults", value.Steps)
	}
	if value.stepsConfigured {
		t.Fatal("broken steps must not be marked as configured")
	}
}
