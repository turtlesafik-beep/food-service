package products

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func getCategoriesThroughHandler(t *testing.T, handler *Handler, target string) []Category {
	t.Helper()

	recorder := httptest.NewRecorder()
	handler.GetCategories(recorder, httptest.NewRequest(http.MethodGet, target, nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("get categories %s status = %d: %s", target, recorder.Code, recorder.Body.String())
	}

	var categories []Category
	if err := json.NewDecoder(recorder.Body).Decode(&categories); err != nil {
		t.Fatalf("decode categories: %v", err)
	}
	return categories
}

func categoryNameByID(categories []Category, id int64) string {
	for _, category := range categories {
		if category.ID == id {
			return category.Name
		}
	}
	return ""
}

func TestPublicCategoriesLocalizeFilterNames(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	dishCategory := createTestCategory(t, service, "Десерты | Postres", MenuTypeHome)
	drinksCategory := createTestCategory(t, service, "Напитки |", MenuTypeHome)
	snacksCategory := createTestCategory(t, service, "Закуски", MenuTypeHome)

	russian := getCategoriesThroughHandler(t, handler, "/api/categories?menu=home&lang=ru")
	if got := categoryNameByID(russian, dishCategory); got != "Десерты" {
		t.Errorf("Russian dessert filter = %q, want %q", got, "Десерты")
	}
	if got := categoryNameByID(russian, drinksCategory); got != "Напитки" {
		t.Errorf("Russian drinks filter = %q, want %q", got, "Напитки")
	}
	if got := categoryNameByID(russian, snacksCategory); got != "Закуски" {
		t.Errorf("Russian snacks filter = %q, want %q", got, "Закуски")
	}

	spanish := getCategoriesThroughHandler(t, handler, "/api/categories?menu=home&lang=es")
	if got := categoryNameByID(spanish, dishCategory); got != "Postres" {
		t.Errorf("Spanish dessert filter = %q, want %q", got, "Postres")
	}
	// An empty Spanish part falls back to the Russian original.
	if got := categoryNameByID(spanish, drinksCategory); got != "Напитки" {
		t.Errorf("Spanish drinks filter = %q, want %q", got, "Напитки")
	}
	// A name without a separator is shown unchanged in both languages.
	if got := categoryNameByID(spanish, snacksCategory); got != "Закуски" {
		t.Errorf("Spanish snacks filter = %q, want %q", got, "Закуски")
	}

	// Localization must not change IDs: the storefront filters dishes by ID.
	for i := range russian {
		if russian[i].ID != spanish[i].ID {
			t.Fatalf("category order or IDs changed between languages: %+v vs %+v", russian, spanish)
		}
	}
}

func TestAdminCategoryAPIKeepsFullBilingualName(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	createRecorder := httptest.NewRecorder()
	createRequest := httptest.NewRequest(
		http.MethodPost,
		"/api/admin/categories",
		strings.NewReader(`{"name":"Десерты | Postres","menu_type":"home"}`),
	)
	handler.CreateCategory(createRecorder, createRequest)
	if createRecorder.Code != http.StatusCreated {
		t.Fatalf("create category status = %d: %s", createRecorder.Code, createRecorder.Body.String())
	}

	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.NewDecoder(createRecorder.Body).Decode(&created); err != nil {
		t.Fatalf("decode created category: %v", err)
	}

	full := "Напитки | Bebidas"
	updateRecorder := httptest.NewRecorder()
	updateRequest := httptest.NewRequest(
		http.MethodPut,
		"/api/admin/categories/"+strconv.FormatInt(created.ID, 10),
		strings.NewReader(`{"name":"`+full+`"}`),
	)
	handler.UpdateCategory(updateRecorder, updateRequest)
	if updateRecorder.Code != http.StatusNoContent {
		t.Fatalf("update category status = %d: %s", updateRecorder.Code, updateRecorder.Body.String())
	}

	// The admin panel calls this endpoint without "lang", even when the
	// browser prefers Spanish, so it must receive the whole stored value.
	adminRecorder := httptest.NewRecorder()
	adminRequest := httptest.NewRequest(http.MethodGet, "/api/categories?menu=home", nil)
	adminRequest.Header.Set("Accept-Language", "es-ES,es;q=0.9")
	handler.GetCategories(adminRecorder, adminRequest)
	if adminRecorder.Code != http.StatusOK {
		t.Fatalf("admin categories status = %d: %s", adminRecorder.Code, adminRecorder.Body.String())
	}

	var adminCategories []Category
	if err := json.NewDecoder(adminRecorder.Body).Decode(&adminCategories); err != nil {
		t.Fatalf("decode admin categories: %v", err)
	}
	if got := categoryNameByID(adminCategories, created.ID); got != full {
		t.Fatalf("admin category name = %q, want the full stored string %q", got, full)
	}

	spanish := getCategoriesThroughHandler(t, handler, "/api/categories?menu=home&lang=es")
	if got := categoryNameByID(spanish, created.ID); got != "Bebidas" {
		t.Fatalf("public Spanish category name = %q, want %q", got, "Bebidas")
	}
}
