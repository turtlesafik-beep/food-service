package settings

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPublicHandlerReturnsStoredSettings(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	recorder := httptest.NewRecorder()
	handler.GetPublic(recorder, httptest.NewRequest(http.MethodGet, "/api/settings", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	if got := recorder.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}

	var value SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&value); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !value.ShowPrices || value.Currency != CurrencyRUB {
		t.Errorf("response = %+v, want defaults", value)
	}
}

func TestUpdateHandlerRejectsLegacyMXN(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	for _, currency := range []string{"MXN", "EUR"} {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(
			http.MethodPut,
			"/api/admin/settings",
			strings.NewReader(`{"show_prices":false,"currency":"`+currency+`"}`),
		)
		handler.Update(recorder, request)

		if recorder.Code != http.StatusBadRequest {
			t.Fatalf("currency %s status = %d, want 400", currency, recorder.Code)
		}
	}

	value, err := service.Get()
	if err != nil {
		t.Fatalf("get settings: %v", err)
	}
	if !value.ShowPrices || value.Currency != CurrencyRUB {
		t.Errorf("settings changed by invalid request: %+v", value)
	}
}

func TestUpdateHandlerSavesSettings(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPut,
		"/api/admin/settings",
		strings.NewReader(`{"show_prices":false,"currency":"ARS"}`),
	)
	handler.Update(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", recorder.Code, recorder.Body.String())
	}

	var value SiteSettings
	if err := json.NewDecoder(recorder.Body).Decode(&value); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if value.ShowPrices || value.Currency != CurrencyARS {
		t.Errorf("response = %+v, want show_prices=false currency=ARS", value)
	}
}
