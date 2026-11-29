package products

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func createDishThroughHandler(t *testing.T, handler *Handler, body string) *httptest.ResponseRecorder {
	t.Helper()

	request := httptest.NewRequest(http.MethodPost, "/api/admin/dishes", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.CreateDish(recorder, request)

	return recorder
}

func TestDishDescriptionOptionalThroughAPI(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	withoutDescription := createDishThroughHandler(t, handler, `{
		"name": "Без описания",
		"description": "   ",
		"menu_type": "home",
		"ingredients": [{"name": "Соль", "quantity": 1, "unit": "g"}]
	}`)
	if withoutDescription.Code != http.StatusCreated {
		t.Fatalf("create without description status = %d, want 201: %s", withoutDescription.Code, withoutDescription.Body.String())
	}

	withDescription := createDishThroughHandler(t, handler, `{
		"name": "С описанием",
		"description": "Домашняя кухня",
		"menu_type": "home",
		"ingredients": [{"name": "Сахар", "quantity": 1, "unit": "g"}]
	}`)
	if withDescription.Code != http.StatusCreated {
		t.Fatalf("create with description status = %d, want 201: %s", withDescription.Code, withDescription.Body.String())
	}

	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.NewDecoder(withDescription.Body).Decode(&created); err != nil {
		t.Fatalf("decode created dish: %v", err)
	}

	updateRequest := httptest.NewRequest(
		http.MethodPut,
		"/api/admin/dishes/"+strconv.FormatInt(created.ID, 10),
		strings.NewReader(`{
			"name": "С описанием",
			"description": "",
			"menu_type": "home",
			"ingredients": [{"name": "Сахар", "quantity": 1, "unit": "g"}]
		}`),
	)
	updateRequest.Header.Set("Content-Type", "application/json")
	updateRecorder := httptest.NewRecorder()
	handler.UpdateDish(updateRecorder, updateRequest)
	if updateRecorder.Code != http.StatusNoContent {
		t.Fatalf("clear description status = %d, want 204: %s", updateRecorder.Code, updateRecorder.Body.String())
	}

	adminRequest := httptest.NewRequest(http.MethodGet, "/api/admin/dishes", nil)
	adminRecorder := httptest.NewRecorder()
	handler.GetDishes(adminRecorder, adminRequest)
	if adminRecorder.Code != http.StatusOK {
		t.Fatalf("list dishes status = %d, want 200", adminRecorder.Code)
	}
	var dishes []Dish
	if err := json.NewDecoder(adminRecorder.Body).Decode(&dishes); err != nil {
		t.Fatalf("decode dishes: %v", err)
	}
	if len(dishes) != 2 {
		t.Fatalf("dish count = %d, want 2", len(dishes))
	}
	for _, dish := range dishes {
		if dish.Description != "" {
			t.Fatalf("dish %d description = %q, want empty", dish.ID, dish.Description)
		}
	}

	publicRequest := httptest.NewRequest(http.MethodGet, "/api/dishes?menu=home", nil)
	publicRecorder := httptest.NewRecorder()
	handler.GetPublicDishes(publicRecorder, publicRequest)
	if publicRecorder.Code != http.StatusOK {
		t.Fatalf("public dishes status = %d, want 200", publicRecorder.Code)
	}
	var publicDishes []Dish
	if err := json.NewDecoder(publicRecorder.Body).Decode(&publicDishes); err != nil {
		t.Fatalf("decode public dishes: %v", err)
	}
	if len(publicDishes) != 2 {
		t.Fatalf("public dish count = %d, want 2", len(publicDishes))
	}
	for _, dish := range publicDishes {
		if dish.Description != "" {
			t.Fatalf("public dish %d description = %q, want empty", dish.ID, dish.Description)
		}
	}

	missingName := createDishThroughHandler(t, handler, `{
		"name": "   ",
		"description": "Описание без названия",
		"ingredients": [{"name": "Специя", "quantity": 1, "unit": "g"}]
	}`)
	if missingName.Code != http.StatusBadRequest {
		t.Fatalf("create without name status = %d, want 400: %s", missingName.Code, missingName.Body.String())
	}
}
