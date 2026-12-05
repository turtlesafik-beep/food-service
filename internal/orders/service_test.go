package orders

import (
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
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
		CustomerPhone: "+79991234567",
		Buyer:         BuyerSelf,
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
		CustomerPhone: "+79991234567",
		Buyer:         BuyerSelf,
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
		CustomerPhone: "+79991234567",
		Buyer:         BuyerSelf,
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

func TestCreateOrderStoresNormalizedInternationalPhone(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "argentina", input: "+54 9 11 1234-5678", want: "+5491112345678"},
		{name: "spain", input: "+34 612 345 678", want: "+34612345678"},
		{name: "italy found through search", input: "+39 06 1234 5678", want: "+390612345678"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := newTestService(t)
			dishID := seedDishForOrder(t, service, "Борщ", 300)

			result, err := service.CreateOrder(CreateOrderRequest{
				CustomerName:  "Иван",
				CustomerPhone: test.input,
				Buyer:         BuyerSelf,
				Items:         []OrderItemInput{{DishID: dishID, Quantity: 1}},
			})
			if err != nil {
				t.Fatalf("create order: %v", err)
			}

			var stored string
			if err := service.DB.QueryRow(
				`SELECT customer_phone FROM orders WHERE id = ?`,
				result.OrderID,
			).Scan(&stored); err != nil {
				t.Fatalf("read stored phone: %v", err)
			}
			if stored != test.want {
				t.Fatalf("stored phone = %q, want %q", stored, test.want)
			}
			if !strings.HasPrefix(stored, "+") {
				t.Fatalf("stored phone = %q, lost the leading plus", stored)
			}

			adminOrder, err := service.GetAdminOrder(result.OrderID)
			if err != nil {
				t.Fatalf("get admin order: %v", err)
			}
			if adminOrder.CustomerPhone != test.want {
				t.Fatalf("admin phone = %q, want %q", adminOrder.CustomerPhone, test.want)
			}
		})
	}
}

func TestCreateOrderStoresBuyerSelection(t *testing.T) {
	for _, test := range []struct {
		name  string
		buyer string
	}{
		{name: "self", buyer: BuyerSelf},
		{name: "company", buyer: BuyerCompany},
	} {
		t.Run(test.name, func(t *testing.T) {
			service := newTestService(t)
			dishID := seedDishForOrder(t, service, "Борщ", 300)

			result, err := service.CreateOrder(CreateOrderRequest{
				CustomerName:  "Иван",
				CustomerPhone: "+79991234567",
				Buyer:         test.buyer,
				Items:         []OrderItemInput{{DishID: dishID, Quantity: 1}},
			})
			if err != nil {
				t.Fatalf("create order: %v", err)
			}

			order, err := service.GetOrder(result.Token)
			if err != nil {
				t.Fatalf("get order: %v", err)
			}
			if order.Buyer != test.buyer {
				t.Fatalf("order buyer = %q, want %q", order.Buyer, test.buyer)
			}

			adminOrder, err := service.GetAdminOrder(result.OrderID)
			if err != nil {
				t.Fatalf("get admin order: %v", err)
			}
			if adminOrder.Buyer != test.buyer {
				t.Fatalf("admin buyer = %q, want %q", adminOrder.Buyer, test.buyer)
			}

			var stored string
			if err := service.DB.QueryRow(
				`SELECT buyer FROM orders WHERE id = ?`,
				result.OrderID,
			).Scan(&stored); err != nil {
				t.Fatalf("read stored buyer: %v", err)
			}
			if stored != test.buyer {
				t.Fatalf("stored buyer = %q, want %q", stored, test.buyer)
			}
		})
	}
}

func TestCreateOrderRequiresKnownBuyer(t *testing.T) {
	for _, test := range []struct {
		name      string
		buyer     string
		wantError string
	}{
		{name: "missing", buyer: "", wantError: "buyer is required"},
		{name: "unknown", buyer: "someone", wantError: "buyer is invalid"},
	} {
		t.Run(test.name, func(t *testing.T) {
			service := newTestService(t)
			dishID := seedDishForOrder(t, service, "Борщ", 300)

			_, err := service.CreateOrder(CreateOrderRequest{
				CustomerName:  "Иван",
				CustomerPhone: "+79991234567",
				Buyer:         test.buyer,
				Items:         []OrderItemInput{{DishID: dishID, Quantity: 1}},
			})
			if err == nil || err.Error() != test.wantError {
				t.Fatalf("create order error = %v, want %q", err, test.wantError)
			}
			if got := countRows(t, service, `SELECT COUNT(*) FROM orders`); got != 0 {
				t.Fatalf("orders after invalid buyer = %d, want 0", got)
			}
		})
	}
}

func TestCreateOrderRejectsInvalidPhone(t *testing.T) {
	service := newTestService(t)
	dishID := seedDishForOrder(t, service, "Борщ", 300)

	_, err := service.CreateOrder(CreateOrderRequest{
		CustomerName:  "Иван",
		CustomerPhone: "+54 9 11 12",
		Buyer:         BuyerSelf,
		Items:         []OrderItemInput{{DishID: dishID, Quantity: 1}},
	})
	if !errors.Is(err, ErrInvalidPhone) {
		t.Fatalf("create order error = %v, want ErrInvalidPhone", err)
	}

	if got := countRows(t, service, `SELECT COUNT(*) FROM orders`); got != 0 {
		t.Fatalf("orders after invalid phone = %d, want 0", got)
	}
}

func TestValidateOrderRequestEnforcesLimits(t *testing.T) {
	baseRequest := func() CreateOrderRequest {
		return CreateOrderRequest{
			CustomerName:  "Иван",
			CustomerPhone: "+5491112345678",
			Buyer:         BuyerSelf,
			Items:         []OrderItemInput{{DishID: 1, Quantity: 1}},
		}
	}

	items := func(count int) []OrderItemInput {
		result := make([]OrderItemInput, count)
		for index := range result {
			result[index] = OrderItemInput{DishID: int64(index + 1), Quantity: 1}
		}
		return result
	}

	tests := []struct {
		name    string
		mutate  func(*CreateOrderRequest)
		wantErr error
	}{
		{
			name: "name at limit",
			mutate: func(request *CreateOrderRequest) {
				request.CustomerName = strings.Repeat("я", MaxCustomerNameLength)
			},
		},
		{
			name: "name over limit",
			mutate: func(request *CreateOrderRequest) {
				request.CustomerName = strings.Repeat("я", MaxCustomerNameLength+1)
			},
			wantErr: ErrCustomerNameTooLong,
		},
		{
			name: "comment at limit",
			mutate: func(request *CreateOrderRequest) {
				request.Comment = strings.Repeat("я", MaxCommentLength)
			},
		},
		{
			name: "comment over limit",
			mutate: func(request *CreateOrderRequest) {
				request.Comment = strings.Repeat("я", MaxCommentLength+1)
			},
			wantErr: ErrCommentTooLong,
		},
		{
			name: "items at limit",
			mutate: func(request *CreateOrderRequest) {
				request.Items = items(MaxOrderItems)
			},
		},
		{
			name: "items over limit",
			mutate: func(request *CreateOrderRequest) {
				request.Items = items(MaxOrderItems + 1)
			},
			wantErr: ErrTooManyOrderItems,
		},
		{
			name: "quantity at limit",
			mutate: func(request *CreateOrderRequest) {
				request.Items[0].Quantity = MaxItemQuantity
			},
		},
		{
			name: "quantity over limit",
			mutate: func(request *CreateOrderRequest) {
				request.Items[0].Quantity = MaxItemQuantity + 1
			},
			wantErr: ErrItemQuantityTooHigh,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := baseRequest()
			if test.mutate != nil {
				test.mutate(&request)
			}

			err := validateOrderRequest(request)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("validateOrderRequest error = %v, want %v", err, test.wantErr)
			}
		})
	}
}

func TestCreateOrderRejectsLimitsBeforeWriting(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*CreateOrderRequest)
		wantErr error
	}{
		{
			name: "name over limit",
			mutate: func(request *CreateOrderRequest) {
				request.CustomerName = strings.Repeat("я", MaxCustomerNameLength+1)
			},
			wantErr: ErrCustomerNameTooLong,
		},
		{
			name: "comment over limit",
			mutate: func(request *CreateOrderRequest) {
				request.Comment = strings.Repeat("я", MaxCommentLength+1)
			},
			wantErr: ErrCommentTooLong,
		},
		{
			name: "items over limit",
			mutate: func(request *CreateOrderRequest) {
				request.Items = make([]OrderItemInput, MaxOrderItems+1)
				for index := range request.Items {
					request.Items[index] = OrderItemInput{
						DishID:   int64(index + 1),
						Quantity: 1,
					}
				}
			},
			wantErr: ErrTooManyOrderItems,
		},
		{
			name: "quantity over limit",
			mutate: func(request *CreateOrderRequest) {
				request.Items[0].Quantity = MaxItemQuantity + 1
			},
			wantErr: ErrItemQuantityTooHigh,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := newTestService(t)
			dishID := seedDishForOrder(t, service, "Борщ", 300)

			request := CreateOrderRequest{
				CustomerName:  "Иван",
				CustomerPhone: "+5491112345678",
				Buyer:         BuyerSelf,
				Items:         []OrderItemInput{{DishID: dishID, Quantity: 1}},
			}
			test.mutate(&request)

			_, err := service.CreateOrder(request)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("CreateOrder error = %v, want %v", err, test.wantErr)
			}

			if got := countRows(t, service, `SELECT COUNT(*) FROM orders`); got != 0 {
				t.Fatalf("orders after validation error = %d, want 0", got)
			}
			if got := countRows(t, service, `SELECT COUNT(*) FROM notification_outbox`); got != 0 {
				t.Fatalf("outbox after validation error = %d, want 0", got)
			}
		})
	}
}

func TestGetOrdersSearchWorksForE164AndLegacyPhones(t *testing.T) {
	service := newTestService(t)
	dishID := seedDishForOrder(t, service, "Борщ", 300)

	newOrder, err := service.CreateOrder(CreateOrderRequest{
		CustomerName:  "Новый клиент",
		CustomerPhone: "+54 9 11 1234-5678",
		Buyer:         BuyerSelf,
		Items:         []OrderItemInput{{DishID: dishID, Quantity: 1}},
	})
	if err != nil {
		t.Fatalf("create new order: %v", err)
	}

	legacyOrderID, _ := seedOrder(t, service, "legacy-client")
	if _, err := service.DB.Exec(
		`UPDATE orders SET customer_phone = ? WHERE id = ?`,
		"+54 9 11 1234-5678",
		legacyOrderID,
	); err != nil {
		t.Fatalf("set legacy phone: %v", err)
	}

	spanishOrder, err := service.CreateOrder(CreateOrderRequest{
		CustomerName:  "Cliente España",
		CustomerPhone: "+34 612 345 678",
		Buyer:         BuyerSelf,
		Items:         []OrderItemInput{{DishID: dishID, Quantity: 1}},
	})
	if err != nil {
		t.Fatalf("create spanish order: %v", err)
	}

	// A query without formatting characters must find both the E.164 row and
	// the historical row that still contains spaces, plus signs and dashes.
	found, err := service.GetOrders(10, 0, "5491112345678")
	if err != nil {
		t.Fatalf("search by digits: %v", err)
	}
	if !containsOrder(found, newOrder.OrderID) || !containsOrder(found, legacyOrderID) {
		t.Fatalf("digit search returned %#v, want new and legacy orders", found)
	}

	// A formatted new number must match the stored E.164 value.
	found, err = service.GetOrders(10, 0, "+34 612 345 678")
	if err != nil {
		t.Fatalf("search formatted phone: %v", err)
	}
	if len(found) != 1 || found[0].OrderID != spanishOrder.OrderID {
		t.Fatalf("formatted search returned %#v, want only the Spanish order", found)
	}

	// Name search keeps working exactly as before.
	found, err = service.GetOrders(10, 0, "legacy-client")
	if err != nil {
		t.Fatalf("search by name: %v", err)
	}
	if len(found) != 1 || found[0].OrderID != legacyOrderID {
		t.Fatalf("name search returned %#v, want the legacy order", found)
	}
}

func containsOrder(orders []AdminOrder, id int64) bool {
	for _, order := range orders {
		if order.OrderID == id {
			return true
		}
	}
	return false
}

func TestReadingOrdersKeepsLegacyPhoneUnchanged(t *testing.T) {
	service := newTestService(t)
	orderID, _ := seedOrder(t, service, "legacy-display")

	const legacyPhone = "+54 9 11 1234-5678"
	if _, err := service.DB.Exec(
		`UPDATE orders SET customer_phone = ? WHERE id = ?`,
		legacyPhone,
		orderID,
	); err != nil {
		t.Fatalf("set legacy phone: %v", err)
	}

	order, err := service.GetAdminOrder(orderID)
	if err != nil {
		t.Fatalf("get legacy admin order: %v", err)
	}
	if order.CustomerPhone != legacyPhone {
		t.Fatalf("admin phone = %q, want historical %q", order.CustomerPhone, legacyPhone)
	}
	if order.Buyer != "" {
		t.Fatalf("legacy buyer = %q, want an empty historical value", order.Buyer)
	}

	orders, err := service.GetOrders(10, 0, "")
	if err != nil {
		t.Fatalf("list legacy orders: %v", err)
	}
	if len(orders) != 1 || orders[0].CustomerPhone != legacyPhone {
		t.Fatalf("listed phone = %#v, want historical %q", orders, legacyPhone)
	}

	var stored string
	if err := service.DB.QueryRow(
		`SELECT customer_phone FROM orders WHERE id = ?`,
		orderID,
	).Scan(&stored); err != nil {
		t.Fatalf("read stored legacy phone: %v", err)
	}
	if stored != legacyPhone {
		t.Fatalf("stored legacy phone = %q, want unchanged %q", stored, legacyPhone)
	}
}

func TestIngredientChecksAreSharedThroughOrderToken(t *testing.T) {
	service := newTestService(t)

	dishID := seedDishForOrder(t, service, "Борщ", 300)
	result := createTestOrder(t, service, OrderItemInput{DishID: dishID, Quantity: 1})

	order, err := service.GetOrder(result.Token)
	if err != nil {
		t.Fatalf("get order: %v", err)
	}
	if len(order.Ingredients) != 1 || order.Ingredients[0].Checked {
		t.Fatalf("initial ingredients = %#v, want one unchecked ingredient", order.Ingredients)
	}

	ingredient := order.Ingredients[0]
	if err := service.SetIngredientChecked(result.Token, ingredient.Name, ingredient.Unit, true); err != nil {
		t.Fatalf("check ingredient: %v", err)
	}

	// A fresh lookup simulates another device opening the same order link.
	order, err = service.GetOrder(result.Token)
	if err != nil {
		t.Fatalf("get order after check: %v", err)
	}
	if len(order.Ingredients) != 1 || !order.Ingredients[0].Checked {
		t.Fatalf("ingredients after check = %#v, want checked ingredient", order.Ingredients)
	}

	if err := service.SetIngredientChecked(result.Token, ingredient.Name, ingredient.Unit, false); err != nil {
		t.Fatalf("uncheck ingredient: %v", err)
	}
	order, err = service.GetOrder(result.Token)
	if err != nil {
		t.Fatalf("get order after uncheck: %v", err)
	}
	if order.Ingredients[0].Checked {
		t.Fatalf("ingredient stayed checked after uncheck: %#v", order.Ingredients)
	}

	if err := service.SetIngredientChecked(result.Token, "Нет такого", "g", true); !errors.Is(err, ErrIngredientNotFound) {
		t.Fatalf("unknown ingredient error = %v, want ErrIngredientNotFound", err)
	}
	if err := service.SetIngredientChecked("missing-token", ingredient.Name, ingredient.Unit, true); !errors.Is(err, ErrOrderNotFound) {
		t.Fatalf("unknown order error = %v, want ErrOrderNotFound", err)
	}
}

func TestOrderCommentCanBeEditedThroughOrderToken(t *testing.T) {
	service := newTestService(t)

	dishID := seedDishForOrder(t, service, "Борщ", 300)
	result := createTestOrder(t, service, OrderItemInput{DishID: dishID, Quantity: 1})

	order, err := service.GetOrder(result.Token)
	if err != nil {
		t.Fatalf("get order: %v", err)
	}
	if order.Comment != "Без лука" {
		t.Fatalf("initial comment = %q, want %q", order.Comment, "Без лука")
	}

	if err := service.SetOrderComment(result.Token, "  Без лука и чеснока  "); err != nil {
		t.Fatalf("update comment: %v", err)
	}

	// A fresh lookup simulates another device opening the same order link.
	order, err = service.GetOrder(result.Token)
	if err != nil {
		t.Fatalf("get order after comment update: %v", err)
	}
	if order.Comment != "Без лука и чеснока" {
		t.Fatalf("comment after update = %q, want trimmed text", order.Comment)
	}

	adminOrder, err := service.GetAdminOrder(result.OrderID)
	if err != nil {
		t.Fatalf("get admin order: %v", err)
	}
	if adminOrder.Comment != "Без лука и чеснока" {
		t.Fatalf("admin comment = %q, want updated text", adminOrder.Comment)
	}

	if err := service.SetOrderComment(result.Token, "   "); err != nil {
		t.Fatalf("clear comment: %v", err)
	}
	order, err = service.GetOrder(result.Token)
	if err != nil {
		t.Fatalf("get order after clearing comment: %v", err)
	}
	if order.Comment != "" {
		t.Fatalf("comment after clear = %q, want empty", order.Comment)
	}

	if err := service.SetOrderComment(
		result.Token,
		strings.Repeat("я", MaxCommentLength+1),
	); !errors.Is(err, ErrCommentTooLong) {
		t.Fatalf("long comment error = %v, want ErrCommentTooLong", err)
	}
	if err := service.SetOrderComment("missing-token", "text"); !errors.Is(err, ErrOrderNotFound) {
		t.Fatalf("unknown order error = %v, want ErrOrderNotFound", err)
	}
}

func seedCatalogIngredient(t *testing.T, service *Service, name, unit string) int64 {
	t.Helper()

	result, err := service.DB.Exec(
		`INSERT INTO ingredients (name, name_key, unit) VALUES (?, ?, ?)`,
		name,
		name,
		unit,
	)
	if err != nil {
		t.Fatalf("insert catalog ingredient %q: %v", name, err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("get catalog ingredient ID: %v", err)
	}
	return id
}

func TestCreateOrderStoresCustomDishesSeparately(t *testing.T) {
	service := newTestService(t)

	dishID := seedDishForOrder(t, service, "Борщ", 300)
	catalogIngredientID := seedCatalogIngredient(t, service, "Рис", "g")

	result, err := service.CreateOrder(CreateOrderRequest{
		CustomerName:  "Иван",
		CustomerPhone: "+79991234567",
		Buyer:         BuyerSelf,
		Items:         []OrderItemInput{{DishID: dishID, Quantity: 2}},
		CustomDishes: []CustomDishInput{
			{
				Name:        "Плов как дома",
				Description: "Без острого",
				Quantity:    3,
				Ingredients: []CustomDishIngredientInput{
					{IngredientID: catalogIngredientID, Name: "клиентское имя", QuantityText: "300 г"},
					{Name: "Шафран", QuantityText: "по вкусу"},
				},
			},
			{
				Name:     "Салат",
				Quantity: 1,
				Ingredients: []CustomDishIngredientInput{
					{Name: "Огурец", QuantityText: "2 штуки"},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("create order: %v", err)
	}

	order, err := service.GetOrder(result.Token)
	if err != nil {
		t.Fatalf("get order: %v", err)
	}

	// The regular total and shopping list keep using only catalog dishes.
	if order.Total == nil || *order.Total != 600 {
		t.Fatalf("order total = %v, want 600", order.Total)
	}
	if len(order.Ingredients) != 1 || order.Ingredients[0].Name != "Ингредиент Борщ" {
		t.Fatalf("regular ingredients = %#v, want only the dish recipe", order.Ingredients)
	}
	if len(order.CustomDishes) != 2 {
		t.Fatalf("custom dishes = %#v, want 2", order.CustomDishes)
	}
	if order.CustomDishes[0].Name != "Плов как дома" || order.CustomDishes[0].Quantity != 3 {
		t.Fatalf("first custom dish = %#v", order.CustomDishes[0])
	}
	if len(order.CustomDishes[0].Ingredients) != 2 {
		t.Fatalf("first custom dish ingredients = %#v", order.CustomDishes[0].Ingredients)
	}
	selected := order.CustomDishes[0].Ingredients[0]
	if selected.IngredientID == nil || *selected.IngredientID != catalogIngredientID {
		t.Fatalf("selected ingredient ID = %v, want %d", selected.IngredientID, catalogIngredientID)
	}
	// The snapshot comes from the catalog, not from the client-provided name.
	if selected.Name != "Рис" {
		t.Fatalf("selected ingredient name = %q, want catalog snapshot", selected.Name)
	}
	custom := order.CustomDishes[0].Ingredients[1]
	if custom.IngredientID != nil || custom.Name != "Шафран" || custom.QuantityText != "по вкусу" {
		t.Fatalf("custom ingredient = %#v", custom)
	}

	// Renaming the catalog ingredient must not rewrite the placed order.
	if _, err := service.DB.Exec(`UPDATE ingredients SET name = 'Basmati' WHERE id = ?`, catalogIngredientID); err != nil {
		t.Fatalf("rename catalog ingredient: %v", err)
	}
	order, err = service.GetOrder(result.Token)
	if err != nil {
		t.Fatalf("get order after catalog rename: %v", err)
	}
	if got := order.CustomDishes[0].Ingredients[0].Name; got != "Рис" {
		t.Fatalf("custom ingredient snapshot = %q, want unchanged", got)
	}

	adminOrder, err := service.GetAdminOrder(result.OrderID)
	if err != nil {
		t.Fatalf("get admin order: %v", err)
	}
	if len(adminOrder.CustomDishes) != 2 {
		t.Fatalf("admin custom dishes = %#v, want 2", adminOrder.CustomDishes)
	}
	if adminOrder.Total == nil || *adminOrder.Total != 600 {
		t.Fatalf("admin total = %v, want 600 without custom dishes", adminOrder.Total)
	}
}

func TestCreateOrderAcceptsOnlyCustomDishes(t *testing.T) {
	service := newTestService(t)

	result, err := service.CreateOrder(CreateOrderRequest{
		CustomerName:  "Иван",
		CustomerPhone: "+79991234567",
		Buyer:         BuyerSelf,
		CustomDishes: []CustomDishInput{
			{
				Name:     "Своё блюдо",
				Quantity: 1,
				Ingredients: []CustomDishIngredientInput{
					{Name: "Соль", QuantityText: "щепотка"},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("create custom-only order: %v", err)
	}

	order, err := service.GetOrder(result.Token)
	if err != nil {
		t.Fatalf("get order: %v", err)
	}
	if len(order.Items) != 0 || len(order.Ingredients) != 0 {
		t.Fatalf("regular order data = %#v/%#v, want empty", order.Items, order.Ingredients)
	}
	if len(order.CustomDishes) != 1 || order.CustomDishes[0].Name != "Своё блюдо" {
		t.Fatalf("custom dishes = %#v", order.CustomDishes)
	}
	if order.Total == nil || *order.Total != 0 {
		t.Fatalf("custom-only total = %v, want 0", order.Total)
	}
}

func TestCreateOrderValidatesCustomDishes(t *testing.T) {
	valid := func() []CustomDishInput {
		return []CustomDishInput{
			{
				Name:     "Своё блюдо",
				Quantity: 1,
				Ingredients: []CustomDishIngredientInput{
					{Name: "Соль", QuantityText: "по вкусу"},
				},
			},
		}
	}

	tests := []struct {
		name      string
		mutate    func(*CreateOrderRequest)
		wantError string
	}{
		{
			name: "missing name",
			mutate: func(request *CreateOrderRequest) {
				request.CustomDishes[0].Name = ""
			},
			wantError: "custom dish 1 name is required",
		},
		{
			name: "missing ingredients",
			mutate: func(request *CreateOrderRequest) {
				request.CustomDishes[0].Ingredients = nil
			},
			wantError: "custom dish 1 must contain at least one ingredient",
		},
		{
			name: "quantity over limit",
			mutate: func(request *CreateOrderRequest) {
				request.CustomDishes[0].Quantity = MaxCustomDishQuantity + 1
			},
			wantError: "custom dish 1 quantity exceeds maximum",
		},
		{
			name: "custom ingredient without name",
			mutate: func(request *CreateOrderRequest) {
				request.CustomDishes[0].Ingredients[0].Name = ""
			},
			wantError: "custom dish 1 ingredient 1 name is required",
		},
		{
			name: "ingredient without quantity",
			mutate: func(request *CreateOrderRequest) {
				request.CustomDishes[0].Ingredients[0].QuantityText = ""
			},
			wantError: "custom dish 1 ingredient 1 quantity is required",
		},
		{
			name: "too many custom dishes",
			mutate: func(request *CreateOrderRequest) {
				request.CustomDishes = make([]CustomDishInput, MaxCustomDishes+1)
				for i := range request.CustomDishes {
					request.CustomDishes[i] = valid()[0]
				}
			},
			wantError: "order contains too many custom dishes",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := newTestService(t)
			request := CreateOrderRequest{
				CustomerName:  "Иван",
				CustomerPhone: "+79991234567",
				Buyer:         BuyerSelf,
				CustomDishes:  valid(),
			}
			test.mutate(&request)

			_, err := service.CreateOrder(request)
			if err == nil || err.Error() != test.wantError {
				t.Fatalf("error = %v, want %q", err, test.wantError)
			}
			if got := countRows(t, service, `SELECT COUNT(*) FROM orders`); got != 0 {
				t.Fatalf("orders after invalid custom dish = %d, want 0", got)
			}
		})
	}
}

func TestCreateOrderRejectsMissingCatalogIngredient(t *testing.T) {
	service := newTestService(t)

	_, err := service.CreateOrder(CreateOrderRequest{
		CustomerName:  "Иван",
		CustomerPhone: "+79991234567",
		Buyer:         BuyerSelf,
		CustomDishes: []CustomDishInput{
			{
				Name:     "Своё блюдо",
				Quantity: 1,
				Ingredients: []CustomDishIngredientInput{
					{IngredientID: 99999, QuantityText: "300 г"},
				},
			},
		},
	})
	if err == nil || err.Error() != "custom dish ingredient not found: 99999" {
		t.Fatalf("error = %v, want missing ingredient", err)
	}
	if got := countRows(t, service, `SELECT COUNT(*) FROM orders`); got != 0 {
		t.Fatalf("orders after missing ingredient = %d, want 0", got)
	}
}

func TestDeleteOrderRemovesCustomDishes(t *testing.T) {
	service := newTestService(t)

	result, err := service.CreateOrder(CreateOrderRequest{
		CustomerName:  "Иван",
		CustomerPhone: "+79991234567",
		Buyer:         BuyerSelf,
		CustomDishes: []CustomDishInput{
			{
				Name:     "Своё блюдо",
				Quantity: 1,
				Ingredients: []CustomDishIngredientInput{
					{Name: "Соль", QuantityText: "по вкусу"},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("create order: %v", err)
	}

	if err := service.DeleteOrder(result.OrderID); err != nil {
		t.Fatalf("delete order: %v", err)
	}

	if got := countRows(t, service, `SELECT COUNT(*) FROM order_custom_dishes`); got != 0 {
		t.Fatalf("custom dishes after delete = %d, want 0", got)
	}
	if got := countRows(t, service, `SELECT COUNT(*) FROM order_custom_dish_ingredients`); got != 0 {
		t.Fatalf("custom ingredients after delete = %d, want 0", got)
	}
}
