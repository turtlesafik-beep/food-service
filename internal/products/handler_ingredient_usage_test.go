package products

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetIngredientUsageHandlerReturnsDishes(t *testing.T) {
	service := newTestService(t)

	dishID := createTestDish(t, service, "Борщ", stringPtr(MenuTypeHome))

	ingredients, err := service.GetIngredients()
	if err != nil {
		t.Fatalf("get ingredients: %v", err)
	}
	if len(ingredients) == 0 {
		t.Fatal("expected at least one ingredient")
	}

	handler := &Handler{Service: service}
	request := httptest.NewRequest(
		http.MethodGet,
		fmt.Sprintf("/api/admin/ingredients/%d/usage", ingredients[0].ID),
		nil,
	)
	recorder := httptest.NewRecorder()

	handler.GetIngredientUsage(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}

	var payload struct {
		Dishes []IngredientUsageDish `json:"dishes"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if len(payload.Dishes) != 1 {
		t.Fatalf("dishes length = %d, want 1", len(payload.Dishes))
	}
	if payload.Dishes[0].ID != dishID {
		t.Errorf("dish id = %d, want %d", payload.Dishes[0].ID, dishID)
	}
	if payload.Dishes[0].Name != "Борщ" {
		t.Errorf("dish name = %q, want %q", payload.Dishes[0].Name, "Борщ")
	}
}

func TestGetIngredientUsageHandlerRejectsInvalidID(t *testing.T) {
	handler := &Handler{Service: newTestService(t)}
	request := httptest.NewRequest(
		http.MethodGet,
		"/api/admin/ingredients/not-a-number/usage",
		nil,
	)
	recorder := httptest.NewRecorder()

	handler.GetIngredientUsage(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}
