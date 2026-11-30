package products

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func getPublicDishesThroughHandler(t *testing.T, handler *Handler, target string, acceptLanguage string) []Dish {
	t.Helper()

	request := httptest.NewRequest(http.MethodGet, target, nil)
	if acceptLanguage != "" {
		request.Header.Set("Accept-Language", acceptLanguage)
	}

	recorder := httptest.NewRecorder()
	handler.GetPublicDishes(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("get public dishes %s status = %d: %s", target, recorder.Code, recorder.Body.String())
	}

	var dishes []Dish
	if err := json.NewDecoder(recorder.Body).Decode(&dishes); err != nil {
		t.Fatalf("decode public dishes: %v", err)
	}
	return dishes
}

func dishByID(dishes []Dish, id int64) *Dish {
	for i := range dishes {
		if dishes[i].ID == id {
			return &dishes[i]
		}
	}
	return nil
}

func ingredientNamesByName(ingredients []RecipeIngredient) map[string]RecipeIngredient {
	result := make(map[string]RecipeIngredient, len(ingredients))
	for _, ingredient := range ingredients {
		result[ingredient.Name] = ingredient
	}
	return result
}

func TestPublicDishesLocalizeNameDescriptionAndIngredients(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	borschID, err := service.CreateDish(DishInput{
		Name:        "Борщ | Borsch",
		Description: "Домашний борщ | Sopa casera",
		Price:       pricePtr(100),
		MenuType:    stringPtr(MenuTypeHome),
		Ingredients: []RecipeIngredientInput{
			{Name: "Картофель | Patatas", Quantity: 100, Unit: "g"},
			{Name: "Лук |", Quantity: 50, Unit: "g"},
			{Name: "Соль", Quantity: 5, Unit: "g"},
		},
	})
	if err != nil {
		t.Fatalf("create translated dish: %v", err)
	}

	cutletsID, err := service.CreateDish(DishInput{
		Name:        "Котлеты |",
		Description: "",
		Price:       pricePtr(200),
		MenuType:    stringPtr(MenuTypeHome),
		Ingredients: []RecipeIngredientInput{
			{Name: "Мясо | Carne", Quantity: 200, Unit: "g"},
		},
	})
	if err != nil {
		t.Fatalf("create dish with empty Spanish name: %v", err)
	}

	pilafID, err := service.CreateDish(DishInput{
		Name:        "Плов",
		Description: "Рассыпчатый плов",
		Price:       pricePtr(300),
		MenuType:    stringPtr(MenuTypeHome),
		Ingredients: []RecipeIngredientInput{
			{Name: "Рис | Arroz", Quantity: 150, Unit: "g"},
		},
	})
	if err != nil {
		t.Fatalf("create dish without separator: %v", err)
	}

	russian := getPublicDishesThroughHandler(t, handler, "/api/dishes?menu=home&lang=ru", "")
	borsch := dishByID(russian, borschID)
	if borsch == nil {
		t.Fatalf("Russian catalog has no dish %d", borschID)
	}
	if borsch.Name != "Борщ" {
		t.Errorf("Russian dish name = %q, want %q", borsch.Name, "Борщ")
	}
	if borsch.Description != "Домашний борщ" {
		t.Errorf("Russian dish description = %q, want %q", borsch.Description, "Домашний борщ")
	}
	if borsch.Price == nil || *borsch.Price != 100 {
		t.Errorf("Russian dish price = %v, want unchanged 100", borsch.Price)
	}
	if borsch.WeightGrams != nil {
		t.Errorf("Russian dish weight = %v, want unchanged nil", borsch.WeightGrams)
	}
	if got := ingredientNamesByName(borsch.Ingredients); len(got) != 3 ||
		got["Картофель"].Quantity != 100 ||
		got["Лук"].Quantity != 50 ||
		got["Соль"].Quantity != 5 {
		t.Errorf("Russian ingredients = %#v, want localized names with unchanged quantities", borsch.Ingredients)
	}

	if cutlets := dishByID(russian, cutletsID); cutlets == nil || cutlets.Name != "Котлеты" {
		t.Errorf("Russian dish with empty Spanish part = %#v, want name %q", cutlets, "Котлеты")
	}
	if pilaf := dishByID(russian, pilafID); pilaf == nil || pilaf.Name != "Плов" {
		t.Errorf("Russian dish without separator = %#v, want name %q", pilaf, "Плов")
	}

	spanish := getPublicDishesThroughHandler(t, handler, "/api/dishes?menu=home&lang=es", "")
	borsch = dishByID(spanish, borschID)
	if borsch == nil {
		t.Fatalf("Spanish catalog has no dish %d", borschID)
	}
	if borsch.Name != "Borsch" {
		t.Errorf("Spanish dish name = %q, want %q", borsch.Name, "Borsch")
	}
	if borsch.Description != "Sopa casera" {
		t.Errorf("Spanish dish description = %q, want %q", borsch.Description, "Sopa casera")
	}
	spanishIngredients := ingredientNamesByName(borsch.Ingredients)
	if len(spanishIngredients) != 3 {
		t.Errorf("Spanish ingredient count = %d, want 3", len(spanishIngredients))
	}
	if _, ok := spanishIngredients["Patatas"]; !ok {
		t.Errorf("Spanish ingredients = %#v, want %q", borsch.Ingredients, "Patatas")
	}
	// Empty Spanish parts and values without a separator keep the Russian text.
	if _, ok := spanishIngredients["Лук"]; !ok {
		t.Errorf("Spanish ingredients = %#v, want fallback %q", borsch.Ingredients, "Лук")
	}
	if _, ok := spanishIngredients["Соль"]; !ok {
		t.Errorf("Spanish ingredients = %#v, want fallback %q", borsch.Ingredients, "Соль")
	}
	if got := spanishIngredients["Patatas"].Quantity; got != 100 {
		t.Errorf("localized ingredient quantity = %v, want 100", got)
	}

	cutlets := dishByID(spanish, cutletsID)
	if cutlets == nil {
		t.Fatalf("Spanish catalog has no dish %d", cutletsID)
	}
	if cutlets.Name != "Котлеты" {
		t.Errorf("empty Spanish name = %q, want Russian original %q", cutlets.Name, "Котлеты")
	}
	if cutlets.Description != "" {
		t.Errorf("empty description = %q, want empty", cutlets.Description)
	}

	pilaf := dishByID(spanish, pilafID)
	if pilaf == nil {
		t.Fatalf("Spanish catalog has no dish %d", pilafID)
	}
	if pilaf.Name != "Плов" || pilaf.Description != "Рассыпчатый плов" {
		t.Errorf("dish without separator = %#v, want unchanged Russian text", pilaf)
	}

	// Only the first "|" is a separator; the rest stays in the Spanish part.
	multiID, err := service.CreateDish(DishInput{
		Name:        "Набор | Uno | Dos",
		Description: "",
		Price:       pricePtr(400),
		MenuType:    stringPtr(MenuTypeHome),
		Ingredients: []RecipeIngredientInput{
			{Name: "Специя | Especia", Quantity: 1, Unit: "g"},
		},
	})
	if err != nil {
		t.Fatalf("create dish with several separators: %v", err)
	}
	spanish = getPublicDishesThroughHandler(t, handler, "/api/dishes?menu=home&lang=es", "")
	if dish := dishByID(spanish, multiID); dish == nil || dish.Name != "Uno | Dos" {
		t.Errorf("several separators = %#v, want name %q", dish, "Uno | Dos")
	}
}

func TestPublicDishesUseAcceptLanguageWithoutQuery(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	id, err := service.CreateDish(DishInput{
		Name:        "Салат | Ensalada",
		Description: "Свежий салат | Ensalada fresca",
		Price:       pricePtr(100),
		MenuType:    stringPtr(MenuTypeHome),
		Ingredients: []RecipeIngredientInput{
			{Name: "Огурец | Pepino", Quantity: 1, Unit: "pcs"},
		},
	})
	if err != nil {
		t.Fatalf("create dish: %v", err)
	}

	spanish := getPublicDishesThroughHandler(
		t,
		handler,
		"/api/dishes?menu=home",
		"es-AR,es;q=0.9,en;q=0.8",
	)
	dish := dishByID(spanish, id)
	if dish == nil {
		t.Fatalf("Spanish catalog has no dish %d", id)
	}
	if dish.Name != "Ensalada" || dish.Description != "Ensalada fresca" {
		t.Errorf("Accept-Language dish = %#v, want Spanish text", dish)
	}
	if len(dish.Ingredients) != 1 || dish.Ingredients[0].Name != "Pepino" {
		t.Errorf("Accept-Language ingredients = %#v, want Spanish name", dish.Ingredients)
	}

	russian := getPublicDishesThroughHandler(
		t,
		handler,
		"/api/dishes?menu=home",
		"ru-RU,ru;q=0.9",
	)
	dish = dishByID(russian, id)
	if dish == nil || dish.Name != "Салат" || dish.Ingredients[0].Name != "Огурец" {
		t.Errorf("Accept-Language Russian dish = %#v, want Russian text", dish)
	}
}

func TestAdminDishAndRecipeKeepFullBilingualStrings(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	fullName := "Домашние котлеты | Albóndigas caseras"
	fullDescription := "Сочные котлеты | Albóndigas jugosas"
	fullIngredient := "Картофель | Patatas"

	id, err := service.CreateDish(DishInput{
		Name:        fullName,
		Description: fullDescription,
		Price:       pricePtr(100),
		MenuType:    stringPtr(MenuTypeHome),
		Ingredients: []RecipeIngredientInput{
			{Name: fullIngredient, Quantity: 100, Unit: "g"},
		},
	})
	if err != nil {
		t.Fatalf("create dish: %v", err)
	}

	adminRequest := httptest.NewRequest(http.MethodGet, "/api/admin/dishes", nil)
	adminRequest.Header.Set("Accept-Language", "es-ES,es;q=0.9")
	adminRecorder := httptest.NewRecorder()
	handler.GetDishes(adminRecorder, adminRequest)
	if adminRecorder.Code != http.StatusOK {
		t.Fatalf("admin dishes status = %d: %s", adminRecorder.Code, adminRecorder.Body.String())
	}

	var dishes []Dish
	if err := json.NewDecoder(adminRecorder.Body).Decode(&dishes); err != nil {
		t.Fatalf("decode admin dishes: %v", err)
	}
	dish := dishByID(dishes, id)
	if dish == nil {
		t.Fatalf("admin catalog has no dish %d", id)
	}
	if dish.Name != fullName {
		t.Errorf("admin dish name = %q, want full stored %q", dish.Name, fullName)
	}
	if dish.Description != fullDescription {
		t.Errorf("admin dish description = %q, want full stored %q", dish.Description, fullDescription)
	}

	recipeRequest := httptest.NewRequest(
		http.MethodGet,
		"/api/admin/dishes/"+strconv.FormatInt(id, 10)+"/recipe",
		nil,
	)
	recipeRequest.Header.Set("Accept-Language", "es-ES,es;q=0.9")
	recipeRecorder := httptest.NewRecorder()
	handler.GetRecipe(recipeRecorder, recipeRequest)
	if recipeRecorder.Code != http.StatusOK {
		t.Fatalf("admin recipe status = %d: %s", recipeRecorder.Code, recipeRecorder.Body.String())
	}

	var recipe []RecipeIngredient
	if err := json.NewDecoder(recipeRecorder.Body).Decode(&recipe); err != nil {
		t.Fatalf("decode admin recipe: %v", err)
	}
	if len(recipe) != 1 || recipe[0].Name != fullIngredient {
		t.Fatalf("admin recipe = %#v, want full stored ingredient %q", recipe, fullIngredient)
	}
}

func TestAdminDishUpdateKeepsBilingualString(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	id, err := service.CreateDish(DishInput{
		Name:        "Борщ | Borsch",
		Description: "Домашний борщ | Sopa casera",
		Price:       pricePtr(100),
		MenuType:    stringPtr(MenuTypeHome),
		Ingredients: []RecipeIngredientInput{
			{Name: "Свёкла | Remolacha", Quantity: 100, Unit: "g"},
		},
	})
	if err != nil {
		t.Fatalf("create dish: %v", err)
	}

	// Save the form value unchanged through the service and read it back from
	// the admin endpoint: the Spanish part must never be trimmed.
	fullName := "Борщ | Borsch"
	if err := service.UpdateDish(id, DishInput{
		Name:        fullName,
		Description: "Домашний борщ | Sopa casera",
		Price:       pricePtr(100),
		MenuType:    stringPtr(MenuTypeHome),
	}); err != nil {
		t.Fatalf("update dish: %v", err)
	}

	adminRequest := httptest.NewRequest(http.MethodGet, "/api/admin/dishes", nil)
	adminRecorder := httptest.NewRecorder()
	handler.GetDishes(adminRecorder, adminRequest)
	if adminRecorder.Code != http.StatusOK {
		t.Fatalf("admin dishes status = %d", adminRecorder.Code)
	}

	var dishes []Dish
	if err := json.NewDecoder(adminRecorder.Body).Decode(&dishes); err != nil {
		t.Fatalf("decode admin dishes: %v", err)
	}
	dish := dishByID(dishes, id)
	if dish == nil || dish.Name != fullName {
		t.Fatalf("admin dish after unchanged save = %#v, want full %q", dish, fullName)
	}

	var storedName string
	if err := service.DB.QueryRow(`SELECT name FROM dishes WHERE id = ?`, id).Scan(&storedName); err != nil {
		t.Fatalf("read stored dish name: %v", err)
	}
	if storedName != fullName {
		t.Fatalf("stored dish name = %q, want full %q", storedName, fullName)
	}
}
