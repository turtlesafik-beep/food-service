package analytics

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandlerOverviewDefaultsTo30Days(t *testing.T) {
	service, _ := newTestService(t)
	handler := &Handler{Service: service}

	request := httptest.NewRequest(http.MethodGet, "/api/admin/analytics/overview", nil)
	recorder := httptest.NewRecorder()

	handler.Overview(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %q", recorder.Code, recorder.Body.String())
	}

	var overview Overview
	if err := json.Unmarshal(recorder.Body.Bytes(), &overview); err != nil {
		t.Fatalf("decode overview response: %v", err)
	}
	if overview.Days != 30 {
		t.Fatalf("days = %d, want 30", overview.Days)
	}
}

func TestHandlerOverviewRejectsUnsupportedPeriod(t *testing.T) {
	service, _ := newTestService(t)
	handler := &Handler{Service: service}

	for _, days := range []string{"0", "14", "365", "abc"} {
		request := httptest.NewRequest(
			http.MethodGet,
			"/api/admin/analytics/overview?days="+days,
			nil,
		)
		recorder := httptest.NewRecorder()

		handler.Overview(recorder, request)

		if recorder.Code != http.StatusBadRequest {
			t.Fatalf("days=%s status = %d, want 400", days, recorder.Code)
		}
	}
}
