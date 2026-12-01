package orders

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"food-service/internal/database"
)

func newTestService(t *testing.T) *Service {
	t.Helper()

	db, err := sql.Open(
		"sqlite",
		"file:"+filepath.Join(t.TempDir(), "test.db")+"?_pragma=foreign_keys(1)",
	)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() {
		db.Close()
	})

	if err := database.InitSchema(db); err != nil {
		t.Fatalf("init test schema: %v", err)
	}

	return &Service{DB: db}
}

func seedOrder(t *testing.T, service *Service, name string) (int64, int64) {
	t.Helper()

	result, err := service.DB.Exec(
		`INSERT INTO orders (token_hash, token, customer_name, customer_phone)
		 VALUES (?, ?, ?, ?)`,
		name, name, name, "+70000000000",
	)
	if err != nil {
		t.Fatalf("insert order %q: %v", name, err)
	}

	orderID, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("get order ID: %v", err)
	}

	result, err = service.DB.Exec(
		`INSERT INTO order_items (order_id, dish_name, quantity, unit_price)
		 VALUES (?, ?, ?, ?)`,
		orderID, "Test dish", 1, 100,
	)
	if err != nil {
		t.Fatalf("insert order item: %v", err)
	}

	itemID, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("get order item ID: %v", err)
	}

	if _, err := service.DB.Exec(
		`INSERT INTO order_ingredients (order_item_id, ingredient_name, unit, quantity)
		 VALUES (?, ?, ?, ?)`,
		itemID, "Test ingredient", "g", 10,
	); err != nil {
		t.Fatalf("insert order ingredient: %v", err)
	}

	return orderID, itemID
}

func countRows(t *testing.T, service *Service, query string, args ...any) int {
	t.Helper()

	var count int
	if err := service.DB.QueryRow(query, args...).Scan(&count); err != nil {
		t.Fatalf("count rows: %v", err)
	}

	return count
}

func TestDeleteOrderRemovesOrderAndRelatedRows(t *testing.T) {
	service := newTestService(t)

	orderID, itemID := seedOrder(t, service, "delete-me")
	otherOrderID, otherItemID := seedOrder(t, service, "keep-me")

	if err := service.DeleteOrder(orderID); err != nil {
		t.Fatalf("delete order: %v", err)
	}

	if got := countRows(t, service, `SELECT COUNT(*) FROM orders WHERE id = ?`, orderID); got != 0 {
		t.Errorf("deleted order rows = %d, want 0", got)
	}
	if got := countRows(t, service, `SELECT COUNT(*) FROM order_items WHERE id = ?`, itemID); got != 0 {
		t.Errorf("deleted order item rows = %d, want 0", got)
	}
	if got := countRows(t, service, `SELECT COUNT(*) FROM order_ingredients WHERE order_item_id = ?`, itemID); got != 0 {
		t.Errorf("deleted order ingredient rows = %d, want 0", got)
	}

	if got := countRows(t, service, `SELECT COUNT(*) FROM orders WHERE id = ?`, otherOrderID); got != 1 {
		t.Errorf("other order rows = %d, want 1", got)
	}
	if got := countRows(t, service, `SELECT COUNT(*) FROM order_items WHERE id = ?`, otherItemID); got != 1 {
		t.Errorf("other order item rows = %d, want 1", got)
	}
	if got := countRows(t, service, `SELECT COUNT(*) FROM order_ingredients WHERE order_item_id = ?`, otherItemID); got != 1 {
		t.Errorf("other order ingredient rows = %d, want 1", got)
	}
}

func TestDeleteOrderNotFound(t *testing.T) {
	service := newTestService(t)

	err := service.DeleteOrder(9999)
	if !errors.Is(err, ErrOrderNotFound) {
		t.Fatalf("delete missing order error = %v, want ErrOrderNotFound", err)
	}
}

func seedDishForOrder(t *testing.T, service *Service, name string, price any) int64 {
	t.Helper()

	ingredientResult, err := service.DB.Exec(
		`INSERT INTO ingredients (name, name_key, unit) VALUES (?, ?, 'g')`,
		"Ингредиент "+name,
		"ингредиент "+name,
	)
	if err != nil {
		t.Fatalf("insert ingredient for %q: %v", name, err)
	}
	ingredientID, err := ingredientResult.LastInsertId()
	if err != nil {
		t.Fatalf("get ingredient ID: %v", err)
	}

	dishResult, err := service.DB.Exec(
		`INSERT INTO dishes (name, description, price, is_available, menu_type)
		 VALUES (?, 'Описание', ?, 1, 'home')`,
		name,
		price,
	)
	if err != nil {
		t.Fatalf("insert dish %q: %v", name, err)
	}
	dishID, err := dishResult.LastInsertId()
	if err != nil {
		t.Fatalf("get dish ID: %v", err)
	}

	if _, err := service.DB.Exec(
		`INSERT INTO dish_ingredients (dish_id, ingredient_id, quantity) VALUES (?, ?, 100)`,
		dishID, ingredientID,
	); err != nil {
		t.Fatalf("insert dish recipe: %v", err)
	}

	return dishID
}

func TestCreateOrderWithOnlyKnownPricesKeepsTotal(t *testing.T) {
	service := newTestService(t)

	first := seedDishForOrder(t, service, "Борщ", 300)
	second := seedDishForOrder(t, service, "Салат", 150)

	result, err := service.CreateOrder(CreateOrderRequest{
		CustomerName:  "Иван",
		CustomerPhone: "+70000000000",
		Items: []OrderItemInput{
			{DishID: first, Quantity: 2},
			{DishID: second, Quantity: 1},
		},
	})
	if err != nil {
		t.Fatalf("create order: %v", err)
	}

	order, err := service.GetAdminOrder(result.OrderID)
	if err != nil {
		t.Fatalf("get admin order: %v", err)
	}
	if order.Total == nil || *order.Total != 750 {
		t.Fatalf("order total = %v, want 750", order.Total)
	}
	for _, item := range order.Items {
		if item.UnitPrice == nil || item.LineTotal == nil {
			t.Fatalf("known item lost its price: %#v", item)
		}
	}

	orders, err := service.GetOrders(10, 0, "")
	if err != nil {
		t.Fatalf("get orders: %v", err)
	}
	if len(orders) != 1 || orders[0].Total == nil || *orders[0].Total != 750 {
		t.Fatalf("list total = %#v, want 750", orders)
	}
}

func TestCreateOrderWithMissingPriceKeepsTotalUnknown(t *testing.T) {
	service := newTestService(t)

	known := seedDishForOrder(t, service, "Борщ", 300)
	unknown := seedDishForOrder(t, service, "Салат без цены", nil)

	result, err := service.CreateOrder(CreateOrderRequest{
		CustomerName:  "Иван",
		CustomerPhone: "+70000000000",
		Items: []OrderItemInput{
			{DishID: known, Quantity: 2},
			{DishID: unknown, Quantity: 3},
		},
	})
	if err != nil {
		t.Fatalf("create order with missing price: %v", err)
	}

	var nullPrices int
	if err := service.DB.QueryRow(
		`SELECT COUNT(*) FROM order_items WHERE order_id = ? AND unit_price IS NULL`,
		result.OrderID,
	).Scan(&nullPrices); err != nil {
		t.Fatalf("count null order prices: %v", err)
	}
	if nullPrices != 1 {
		t.Fatalf("order items with NULL price = %d, want 1", nullPrices)
	}

	order, err := service.GetAdminOrder(result.OrderID)
	if err != nil {
		t.Fatalf("get admin order: %v", err)
	}
	if order.Total != nil {
		t.Fatalf("mixed order total = %d, want nil", *order.Total)
	}

	for _, item := range order.Items {
		switch item.DishName {
		case "Борщ":
			if item.UnitPrice == nil || *item.UnitPrice != 300 {
				t.Fatalf("known item price = %v, want 300", item.UnitPrice)
			}
			if item.LineTotal == nil || *item.LineTotal != 600 {
				t.Fatalf("known item total = %v, want 600", item.LineTotal)
			}
		case "Салат без цены":
			if item.UnitPrice != nil || item.LineTotal != nil {
				t.Fatalf("unknown item got prices: %#v", item)
			}
		default:
			t.Fatalf("unexpected order item %q", item.DishName)
		}
	}

	orders, err := service.GetOrders(10, 0, "")
	if err != nil {
		t.Fatalf("get orders: %v", err)
	}
	if len(orders) != 1 || orders[0].Total != nil {
		t.Fatalf("list total = %#v, want nil", orders)
	}
}

func setShowPrices(t *testing.T, service *Service, enabled bool) {
	t.Helper()

	value := 0
	if enabled {
		value = 1
	}
	if _, err := service.DB.Exec(`UPDATE site_settings SET show_prices = ? WHERE id = 1`, value); err != nil {
		t.Fatalf("set show_prices: %v", err)
	}
}

func createTestOrder(t *testing.T, service *Service, items ...OrderItemInput) CreateOrderResult {
	t.Helper()

	result, err := service.CreateOrder(CreateOrderRequest{
		CustomerName:  "Иван",
		CustomerPhone: "+70000000000",
		Comment:       "Без лука",
		Items:         items,
	})
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	return result
}

func TestOrderSnapshotSurvivesDishAndRecipeChanges(t *testing.T) {
	service := newTestService(t)

	dishID := seedDishForOrder(t, service, "Борщ", 300)
	result := createTestOrder(t, service, OrderItemInput{DishID: dishID, Quantity: 2})

	// Rename the dish, rewrite its description and change both the ingredient
	// name/unit and the recipe amount. The placed order must stay unchanged.
	if _, err := service.DB.Exec(
		`UPDATE dishes SET name = 'Новый борщ', description = 'Новое описание' WHERE id = ?`,
		dishID,
	); err != nil {
		t.Fatalf("rename dish: %v", err)
	}
	if _, err := service.DB.Exec(
		`UPDATE ingredients
		 SET name = 'Свёкла', name_key = 'свёкла', unit = 'pcs'
		 WHERE id = (SELECT ingredient_id FROM dish_ingredients WHERE dish_id = ?)`,
		dishID,
	); err != nil {
		t.Fatalf("rename ingredient: %v", err)
	}
	if _, err := service.DB.Exec(
		`UPDATE dish_ingredients SET quantity = 250 WHERE dish_id = ?`,
		dishID,
	); err != nil {
		t.Fatalf("change recipe: %v", err)
	}

	order, err := service.GetOrder(result.Token)
	if err != nil {
		t.Fatalf("get order: %v", err)
	}

	if len(order.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(order.Items))
	}
	item := order.Items[0]
	if item.DishName != "Борщ" {
		t.Fatalf("dish name = %q, want historical value", item.DishName)
	}
	if item.Description != "Описание" {
		t.Fatalf("description = %q, want historical value", item.Description)
	}
	if item.Quantity != 2 {
		t.Fatalf("quantity = %d, want 2", item.Quantity)
	}
	if item.UnitPrice == nil || *item.UnitPrice != 300 {
		t.Fatalf("unit price = %v, want 300", item.UnitPrice)
	}
	if item.LineTotal == nil || *item.LineTotal != 600 {
		t.Fatalf("line total = %v, want 600", item.LineTotal)
	}

	if len(order.Ingredients) != 1 {
		t.Fatalf("ingredients = %d, want 1", len(order.Ingredients))
	}
	ingredient := order.Ingredients[0]
	if ingredient.Name != "Ингредиент Борщ" || ingredient.Unit != "g" || ingredient.Quantity != 200 {
		t.Fatalf("ingredient snapshot = %#v, want historical values", ingredient)
	}
}

func TestOrderSnapshotSurvivesDishPriceChange(t *testing.T) {
	service := newTestService(t)
	setShowPrices(t, service, true)
	if _, err := service.DB.Exec(`UPDATE site_settings SET currency = 'USD' WHERE id = 1`); err != nil {
		t.Fatalf("set currency: %v", err)
	}

	dishID := seedDishForOrder(t, service, "Борщ", 300)
	result := createTestOrder(t, service, OrderItemInput{DishID: dishID, Quantity: 2})

	if _, err := service.DB.Exec(`UPDATE dishes SET price = 999 WHERE id = ?`, dishID); err != nil {
		t.Fatalf("change dish price: %v", err)
	}
	if _, err := service.DB.Exec(`UPDATE site_settings SET currency = 'ARS' WHERE id = 1`); err != nil {
		t.Fatalf("change site currency: %v", err)
	}

	order, err := service.GetOrder(result.Token)
	if err != nil {
		t.Fatalf("get order: %v", err)
	}
	if !order.ShowPrices {
		t.Fatal("order lost its historical show_prices=true")
	}
	if order.Currency != "USD" {
		t.Fatalf("currency = %q, want historical USD", order.Currency)
	}
	if order.Total == nil || *order.Total != 600 {
		t.Fatalf("total = %v, want 600", order.Total)
	}
	if order.Items[0].UnitPrice == nil || *order.Items[0].UnitPrice != 300 {
		t.Fatalf("unit price = %v, want 300", order.Items[0].UnitPrice)
	}
	if order.Items[0].LineTotal == nil || *order.Items[0].LineTotal != 600 {
		t.Fatalf("line total = %v, want 600", order.Items[0].LineTotal)
	}

	adminOrder, err := service.GetAdminOrder(result.OrderID)
	if err != nil {
		t.Fatalf("get admin order: %v", err)
	}
	if adminOrder.Total == nil || *adminOrder.Total != 600 {
		t.Fatalf("admin total = %v, want 600", adminOrder.Total)
	}

	list, err := service.GetOrders(10, 0, "")
	if err != nil {
		t.Fatalf("get orders: %v", err)
	}
	if len(list) != 1 || list[0].Total == nil || *list[0].Total != 600 {
		t.Fatalf("list total = %#v, want 600", list)
	}
}

func TestOrderSnapshotFreezesPriceVisibility(t *testing.T) {
	service := newTestService(t)

	setShowPrices(t, service, true)
	dishID := seedDishForOrder(t, service, "Борщ", 300)
	withPrices := createTestOrder(t, service, OrderItemInput{DishID: dishID, Quantity: 1})

	// Turning prices off must not hide the prices of an order placed while
	// they were visible.
	setShowPrices(t, service, false)

	oldOrder, err := service.GetOrder(withPrices.Token)
	if err != nil {
		t.Fatalf("get old order: %v", err)
	}
	if !oldOrder.ShowPrices {
		t.Fatal("old order lost its historical show_prices=true")
	}
	if oldOrder.Total == nil || *oldOrder.Total != 300 {
		t.Fatalf("old order total = %v, want 300", oldOrder.Total)
	}
	if oldOrder.Items[0].UnitPrice == nil || *oldOrder.Items[0].UnitPrice != 300 {
		t.Fatalf("old order unit price = %v, want 300", oldOrder.Items[0].UnitPrice)
	}

	withoutPrices := createTestOrder(t, service, OrderItemInput{DishID: dishID, Quantity: 1})

	// Re-enabling prices later must not add them to an order placed while they
	// were hidden.
	setShowPrices(t, service, true)

	hiddenOrder, err := service.GetOrder(withoutPrices.Token)
	if err != nil {
		t.Fatalf("get hidden-price order: %v", err)
	}
	if hiddenOrder.ShowPrices {
		t.Fatal("order placed without prices got show_prices=true retroactively")
	}
	if hiddenOrder.Total != nil {
		t.Fatalf("order without prices got total %d", *hiddenOrder.Total)
	}
	if hiddenOrder.Items[0].UnitPrice != nil || hiddenOrder.Items[0].LineTotal != nil {
		t.Fatalf("order without prices got prices: %#v", hiddenOrder.Items[0])
	}
}

func TestOrderSnapshotSurvivesDishDeletion(t *testing.T) {
	service := newTestService(t)

	dishID := seedDishForOrder(t, service, "Борщ", 300)
	result := createTestOrder(t, service, OrderItemInput{DishID: dishID, Quantity: 1})

	if _, err := service.DB.Exec(`UPDATE order_items SET dish_id = NULL WHERE dish_id = ?`, dishID); err != nil {
		t.Fatalf("detach order items: %v", err)
	}
	for _, query := range []string{
		`DELETE FROM dish_ingredients WHERE dish_id = ?`,
		`DELETE FROM dish_categories WHERE dish_id = ?`,
		`DELETE FROM dishes WHERE id = ?`,
	} {
		if _, err := service.DB.Exec(query, dishID); err != nil {
			t.Fatalf("delete dish dependency: %v", err)
		}
	}

	order, err := service.GetOrder(result.Token)
	if err != nil {
		t.Fatalf("get order after dish deletion: %v", err)
	}
	if order.Items[0].DishName != "Борщ" {
		t.Fatalf("dish name = %q, want historical value", order.Items[0].DishName)
	}
	if len(order.Ingredients) != 1 || order.Ingredients[0].Name != "Ингредиент Борщ" {
		t.Fatalf("ingredients after dish deletion = %#v", order.Ingredients)
	}
	if order.Total == nil || *order.Total != 300 {
		t.Fatalf("total after dish deletion = %v, want 300", order.Total)
	}
}
