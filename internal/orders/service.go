package orders

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"food-service/internal/settings"
)

const (
	// A busy database is expected under a short checkout burst. Retrying the
	// whole transaction keeps the order instead of returning a transient error
	// to the customer.
	createOrderMaxAttempts = 4
	createOrderRetryBase   = 25 * time.Millisecond
	createOrderRetryMax    = 200 * time.Millisecond
)

type Notifications interface {
	EnqueueInTx(tx *sql.Tx, orderID int64) error
	Wake()
}

type Service struct {
	DB            *sql.DB
	Notifications Notifications
}

// normalizedPhoneColumn strips common phone formatting inside SQLite. It is
// used only for searching, so historical rows are never modified.
const normalizedPhoneColumn = `REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(o.customer_phone, ' ', ''), '-', ''), '(', ''), ')', ''), '.', ''), '+', ''), '/', ''), char(9), '')`

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

// isSQLiteBusy reports temporary lock contention. modernc.org/sqlite exposes
// the result code; extended codes share the low byte with SQLITE_BUSY (5) or
// SQLITE_LOCKED (6), so mask before comparing.
func isSQLiteBusy(err error) bool {
	var coder interface{ Code() int }
	if !errors.As(err, &coder) {
		return false
	}

	switch coder.Code() & 0xff {
	case 5, 6:
		return true
	default:
		return false
	}
}

func createOrderRetryDelay(attempt int) time.Duration {
	delay := createOrderRetryBase
	for i := 1; i < attempt; i++ {
		delay *= 2
	}
	if delay > createOrderRetryMax {
		return createOrderRetryMax
	}
	return delay
}

func generateToken() (string, string, error) {
	randomBytes := make([]byte, 32)

	if _, err := rand.Read(randomBytes); err != nil {
		return "", "", fmt.Errorf("generate random token: %w", err)
	}

	token := base64.RawURLEncoding.EncodeToString(randomBytes)

	hash := sha256.Sum256([]byte(token))
	tokenHash := fmt.Sprintf("%x", hash)

	return token, tokenHash, nil
}

func validateOrderRequest(request CreateOrderRequest) error {
	if request.CustomerName == "" {
		return fmt.Errorf("customer name is required")
	}

	// Count user-visible characters, not UTF-8 bytes, so the limit matches the
	// 100-character maximum shown to the client.
	if utf8.RuneCountInString(request.CustomerName) > MaxCustomerNameLength {
		return ErrCustomerNameTooLong
	}

	if utf8.RuneCountInString(request.Comment) > MaxCommentLength {
		return ErrCommentTooLong
	}

	if request.CustomerPhone == "" {
		return fmt.Errorf("customer phone is required")
	}

	if request.Buyer == "" {
		return fmt.Errorf("buyer is required")
	}

	if request.Buyer != BuyerSelf && request.Buyer != BuyerCompany {
		return fmt.Errorf("buyer is invalid")
	}

	if len(request.Items) == 0 && len(request.CustomDishes) == 0 {
		return fmt.Errorf("order must contain at least one item")
	}

	if len(request.Items) > MaxOrderItems {
		return ErrTooManyOrderItems
	}

	seenDishes := make(map[int64]bool)

	for _, item := range request.Items {
		if item.DishID <= 0 {
			return fmt.Errorf("dish ID must be positive")
		}

		if item.Quantity <= 0 {
			return fmt.Errorf("quantity must be positive")
		}

		if item.Quantity > MaxItemQuantity {
			return ErrItemQuantityTooHigh
		}

		if seenDishes[item.DishID] {
			return fmt.Errorf("duplicate dish ID: %d", item.DishID)
		}

		seenDishes[item.DishID] = true
	}

	if len(request.CustomDishes) > MaxCustomDishes {
		return ErrTooManyCustomDishes
	}

	for index, dish := range request.CustomDishes {
		if err := validateCustomDish(index, dish); err != nil {
			return err
		}
	}

	return nil
}

func validateCustomDish(index int, dish CustomDishInput) error {
	if dish.Name == "" {
		return fmt.Errorf("custom dish %d name is required", index+1)
	}
	if utf8.RuneCountInString(dish.Name) > MaxCustomDishNameLength {
		return fmt.Errorf("custom dish %d name is too long", index+1)
	}
	if utf8.RuneCountInString(dish.Description) > MaxCustomDishDescriptionLength {
		return fmt.Errorf("custom dish %d description is too long", index+1)
	}
	if dish.Quantity <= 0 {
		return fmt.Errorf("custom dish %d quantity must be positive", index+1)
	}
	if dish.Quantity > MaxCustomDishQuantity {
		return fmt.Errorf("custom dish %d quantity exceeds maximum", index+1)
	}
	if len(dish.Ingredients) == 0 {
		return fmt.Errorf("custom dish %d must contain at least one ingredient", index+1)
	}
	if len(dish.Ingredients) > MaxCustomDishIngredients {
		return fmt.Errorf("custom dish %d contains too many ingredients", index+1)
	}

	for ingredientIndex, ingredient := range dish.Ingredients {
		position := fmt.Sprintf("custom dish %d ingredient %d", index+1, ingredientIndex+1)

		if ingredient.IngredientID < 0 {
			return fmt.Errorf("%s ID is invalid", position)
		}
		if ingredient.IngredientID == 0 {
			if ingredient.Name == "" {
				return fmt.Errorf("%s name is required", position)
			}
			if utf8.RuneCountInString(ingredient.Name) > MaxCustomDishIngredientName {
				return fmt.Errorf("%s name is too long", position)
			}
		}
		if ingredient.QuantityText == "" {
			return fmt.Errorf("%s quantity is required", position)
		}
		if utf8.RuneCountInString(ingredient.QuantityText) > MaxCustomDishIngredientQuantity {
			return fmt.Errorf("%s quantity is too long", position)
		}
	}

	return nil
}

func normalizeCustomDishes(dishes []CustomDishInput) {
	for dishIndex := range dishes {
		dish := &dishes[dishIndex]
		dish.Name = strings.Join(strings.Fields(dish.Name), " ")
		dish.Description = strings.TrimSpace(dish.Description)

		for ingredientIndex := range dish.Ingredients {
			ingredient := &dish.Ingredients[ingredientIndex]
			ingredient.Name = strings.Join(strings.Fields(ingredient.Name), " ")
			ingredient.QuantityText = strings.Join(strings.Fields(ingredient.QuantityText), " ")
		}
	}
}

func saveCustomDishes(tx *sql.Tx, orderID int64, dishes []CustomDishInput) error {
	for _, dish := range dishes {
		result, err := tx.Exec(
			`INSERT INTO order_custom_dishes (order_id, name, description, quantity)
			 VALUES (?, ?, ?, ?)`,
			orderID,
			dish.Name,
			dish.Description,
			dish.Quantity,
		)
		if err != nil {
			return fmt.Errorf("save custom dish: %w", err)
		}

		customDishID, err := result.LastInsertId()
		if err != nil {
			return fmt.Errorf("get custom dish ID: %w", err)
		}

		for _, ingredient := range dish.Ingredients {
			ingredientName := ingredient.Name
			var ingredientID any

			if ingredient.IngredientID > 0 {
				err := tx.QueryRow(
					`SELECT name FROM ingredients WHERE id = ?`,
					ingredient.IngredientID,
				).Scan(&ingredientName)
				if errors.Is(err, sql.ErrNoRows) {
					return fmt.Errorf("custom dish ingredient not found: %d", ingredient.IngredientID)
				}
				if err != nil {
					return fmt.Errorf("get custom dish ingredient: %w", err)
				}
				ingredientID = ingredient.IngredientID
			}

			if _, err := tx.Exec(
				`INSERT INTO order_custom_dish_ingredients (
					custom_dish_id, ingredient_id, ingredient_name, quantity_text
				) VALUES (?, ?, ?, ?)`,
				customDishID,
				ingredientID,
				ingredientName,
				ingredient.QuantityText,
			); err != nil {
				return fmt.Errorf("save custom dish ingredient: %w", err)
			}
		}
	}

	return nil
}

func (s *Service) CreateOrder(request CreateOrderRequest) (CreateOrderResult, error) {
	request.CustomerName = strings.TrimSpace(request.CustomerName)
	request.CustomerPhone = strings.TrimSpace(request.CustomerPhone)
	request.Buyer = strings.TrimSpace(request.Buyer)
	request.Comment = strings.TrimSpace(request.Comment)
	normalizeCustomDishes(request.CustomDishes)
	if err := validateOrderRequest(request); err != nil {
		return CreateOrderResult{}, err
	}

	// Normalize on the server too: browser-side validation is only a
	// convenience and must never be the only guard for stored data.
	phone, err := normalizePhone(request.CustomerPhone)
	if err != nil {
		return CreateOrderResult{}, err
	}
	request.CustomerPhone = phone

	token, tokenHash, err := generateToken()
	if err != nil {
		return CreateOrderResult{}, err
	}

	for attempt := 1; ; attempt++ {
		result, err := s.createOrder(request, token, tokenHash)
		if err == nil {
			if s.Notifications != nil {
				s.Notifications.Wake()
			}
			return result, nil
		}

		if !isSQLiteBusy(err) {
			return CreateOrderResult{}, err
		}
		if attempt >= createOrderMaxAttempts {
			return CreateOrderResult{}, fmt.Errorf("%w: %v", ErrTemporarilyUnavailable, err)
		}

		time.Sleep(createOrderRetryDelay(attempt))
	}
}

func (s *Service) createOrder(request CreateOrderRequest, token, tokenHash string) (CreateOrderResult, error) {
	tx, err := s.DB.Begin()
	if err != nil {
		return CreateOrderResult{}, fmt.Errorf("begin order transaction: %w", err)
	}
	defer tx.Rollback()

	// Freeze the price policy in the same transaction as the order. Reading the
	// settings here, rather than on the display path, keeps every order stable
	// when the owner changes show_prices or the currency later.
	var showPricesValue int
	currency := settings.DefaultCurrency
	err = tx.QueryRow(`
		SELECT show_prices, currency
		FROM site_settings
		WHERE id = 1
	`).Scan(&showPricesValue, &currency)
	if errors.Is(err, sql.ErrNoRows) {
		showPricesValue = 1
		currency = settings.DefaultCurrency
	} else if err != nil {
		return CreateOrderResult{}, fmt.Errorf("get site settings: %w", err)
	}
	showPrices := showPricesValue != 0
	currency = settings.NormalizeCurrency(currency)

	result, err := tx.Exec(
		`INSERT INTO orders (
			token_hash,
			token,
			customer_name,
			customer_phone,
			buyer,
			comment,
			show_prices,
			currency
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		tokenHash,
		token,
		request.CustomerName,
		request.CustomerPhone,
		request.Buyer,
		request.Comment,
		boolToInt(showPrices),
		currency,
	)
	if err != nil {
		return CreateOrderResult{}, fmt.Errorf("create order: %w", err)
	}

	orderID, err := result.LastInsertId()
	if err != nil {
		return CreateOrderResult{}, fmt.Errorf("get order ID: %w", err)
	}

	var orderTotal int64
	totalKnown := showPrices

	for _, item := range request.Items {
		var (
			dishName    string
			description string
			weightGrams sql.NullInt64
			price       sql.NullInt64
			isAvailable bool
		)

		err := tx.QueryRow(
			`SELECT name, description, weight_grams, price, is_available
		 FROM dishes
		 WHERE id = ?`,
			item.DishID,
		).Scan(&dishName, &description, &weightGrams, &price, &isAvailable)

		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return CreateOrderResult{}, fmt.Errorf("dish not found: %d", item.DishID)
			}
			return CreateOrderResult{}, fmt.Errorf("get dish: %w", err)
		}

		if !isAvailable {
			return CreateOrderResult{}, fmt.Errorf("dish is unavailable: %d", item.DishID)
		}

		var (
			unitPrice sql.NullInt64
			lineTotal sql.NullInt64
		)

		if showPrices {
			if price.Valid {
				unitPrice = price
				total := price.Int64 * int64(item.Quantity)
				lineTotal = sql.NullInt64{Int64: total, Valid: true}
				orderTotal += total
			} else {
				totalKnown = false
			}
		}

		itemResult, err := tx.Exec(
			`INSERT INTO order_items (
			order_id, dish_id, dish_name, description, weight_grams,
			quantity, unit_price, line_total
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			orderID,
			item.DishID,
			dishName,
			description,
			weightGrams,
			item.Quantity,
			unitPrice,
			lineTotal,
		)
		if err != nil {
			return CreateOrderResult{}, fmt.Errorf("save order item: %w", err)
		}

		orderItemID, err := itemResult.LastInsertId()
		if err != nil {
			return CreateOrderResult{}, fmt.Errorf("get order item ID: %w", err)
		}

		rows, err := tx.Query(
			`SELECT i.name, i.unit, di.quantity
	 		FROM dish_ingredients di
	 		JOIN ingredients i ON i.id = di.ingredient_id
	 		WHERE di.dish_id = ?`,
			item.DishID,
		)
		if err != nil {
			return CreateOrderResult{}, fmt.Errorf("get dish recipe: %w", err)
		}

		type recipeIngredient struct {
			name     string
			unit     string
			quantity float64
		}

		var recipe []recipeIngredient

		for rows.Next() {
			var ingredient recipeIngredient

			err := rows.Scan(
				&ingredient.name,
				&ingredient.unit,
				&ingredient.quantity,
			)
			if err != nil {
				rows.Close()
				return CreateOrderResult{}, fmt.Errorf("read dish recipe: %w", err)
			}

			recipe = append(recipe, ingredient)
		}

		if err := rows.Err(); err != nil {
			rows.Close()
			return CreateOrderResult{}, fmt.Errorf("iterate dish recipe: %w", err)
		}

		if err := rows.Close(); err != nil {
			return CreateOrderResult{}, fmt.Errorf("close recipe rows: %w", err)
		}

		if len(recipe) == 0 {
			return CreateOrderResult{}, fmt.Errorf("dish has no ingredients: %d", item.DishID)
		}

		for _, ingredient := range recipe {
			totalQuantity := ingredient.quantity * float64(item.Quantity)

			_, err := tx.Exec(
				`INSERT INTO order_ingredients (
				order_item_id, ingredient_name, unit, quantity
				) VALUES (?, ?, ?, ?)`,
				orderItemID,
				ingredient.name,
				ingredient.unit,
				totalQuantity,
			)
			if err != nil {
				return CreateOrderResult{}, fmt.Errorf("save order ingredient: %w", err)
			}
		}

	}

	if err := saveCustomDishes(tx, orderID, request.CustomDishes); err != nil {
		return CreateOrderResult{}, err
	}

	if showPrices && totalKnown {
		if _, err := tx.Exec(`UPDATE orders SET total = ? WHERE id = ?`, orderTotal, orderID); err != nil {
			return CreateOrderResult{}, fmt.Errorf("save order total: %w", err)
		}
	}

	if s.Notifications != nil {
		if err := s.Notifications.EnqueueInTx(tx, orderID); err != nil {
			return CreateOrderResult{}, fmt.Errorf("enqueue order notifications: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return CreateOrderResult{}, fmt.Errorf("commit order transaction: %w", err)
	}

	return CreateOrderResult{
		OrderID: orderID,
		Token:   token,
	}, nil
}

func (s *Service) GetOrder(token string) (OrderResponse, error) {
	var order OrderResponse

	tokenHash := sha256.Sum256([]byte(token))
	hash := fmt.Sprintf("%x", tokenHash)

	var storedTotal sql.NullInt64
	var showPrices int

	err := s.DB.QueryRow(
		`SELECT id, created_at, buyer, comment, show_prices, currency, total
		FROM orders
		WHERE token_hash = ?`,
		hash,
	).Scan(&order.OrderID, &order.CreatedAt, &order.Buyer, &order.Comment, &showPrices, &order.Currency, &storedTotal)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return OrderResponse{}, fmt.Errorf("order not found")
		}
		return OrderResponse{}, fmt.Errorf("get order: %w", err)
	}

	order.ShowPrices = showPrices != 0

	items, computedTotal, err := loadOrderItems(s.DB, order.OrderID, order.ShowPrices)
	if err != nil {
		return OrderResponse{}, err
	}
	order.Items = items

	if order.ShowPrices {
		if storedTotal.Valid {
			value := storedTotal.Int64
			order.Total = &value
		} else {
			order.Total = computedTotal
		}
	}

	ingredients, err := loadOrderIngredients(s.DB, order.OrderID)
	if err != nil {
		return OrderResponse{}, err
	}
	order.Ingredients = ingredients

	customDishes, err := loadCustomDishes(s.DB, order.OrderID)
	if err != nil {
		return OrderResponse{}, err
	}
	order.CustomDishes = customDishes

	return order, nil
}

// loadOrderItems reads only the frozen order_items snapshot. It never joins
// dishes, so renaming or deleting a dish cannot change a placed order. The
// computed total is a fallback for orders created before line_total existed.
func loadOrderItems(db *sql.DB, orderID int64, showPrices bool) ([]OrderItem, *int64, error) {
	rows, err := db.Query(
		`SELECT dish_name, description, weight_grams, quantity, unit_price, line_total
		FROM order_items
		WHERE order_id = ?
		ORDER BY id`,
		orderID,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("get order items: %w", err)
	}
	defer rows.Close()

	items := make([]OrderItem, 0)
	var total int64
	totalKnown := showPrices

	for rows.Next() {
		var item OrderItem
		var weightGrams sql.NullInt64
		var unitPrice sql.NullInt64
		var lineTotal sql.NullInt64

		if err := rows.Scan(
			&item.DishName,
			&item.Description,
			&weightGrams,
			&item.Quantity,
			&unitPrice,
			&lineTotal,
		); err != nil {
			return nil, nil, fmt.Errorf("read order item: %w", err)
		}

		if weightGrams.Valid {
			weight := int(weightGrams.Int64)
			item.WeightGrams = &weight
		}

		if showPrices {
			if unitPrice.Valid {
				price := unitPrice.Int64
				item.UnitPrice = &price
			}
			if lineTotal.Valid {
				value := lineTotal.Int64
				item.LineTotal = &value
			} else if unitPrice.Valid {
				value := unitPrice.Int64 * int64(item.Quantity)
				item.LineTotal = &value
			}
		}

		if item.LineTotal != nil {
			total += *item.LineTotal
		} else {
			totalKnown = false
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("iterate order items: %w", err)
	}

	if !totalKnown {
		return items, nil, nil
	}

	return items, &total, nil
}

// loadCustomDishes reads only the customer-authored snapshots. It never joins
// dish_ingredients or order_items, so these rows stay out of catalog pricing,
// portions and ingredient statistics.
func loadCustomDishes(db *sql.DB, orderID int64) ([]CustomDish, error) {
	rows, err := db.Query(
		`SELECT cd.id, cd.name, cd.description, cd.quantity,
		        ci.ingredient_id, ci.ingredient_name, ci.quantity_text
		FROM order_custom_dishes cd
		LEFT JOIN order_custom_dish_ingredients ci ON ci.custom_dish_id = cd.id
		WHERE cd.order_id = ?
		ORDER BY cd.id, ci.id`,
		orderID,
	)
	if err != nil {
		return nil, fmt.Errorf("get custom dishes: %w", err)
	}
	defer rows.Close()

	dishes := make([]CustomDish, 0)
	indexByID := make(map[int64]int)

	for rows.Next() {
		var (
			dishesID     int64
			name         string
			description  string
			quantity     int
			ingredientID sql.NullInt64
			ingredient   sql.NullString
			quantityText sql.NullString
		)

		if err := rows.Scan(
			&dishesID,
			&name,
			&description,
			&quantity,
			&ingredientID,
			&ingredient,
			&quantityText,
		); err != nil {
			return nil, fmt.Errorf("read custom dish: %w", err)
		}

		index, exists := indexByID[dishesID]
		if !exists {
			dishes = append(dishes, CustomDish{
				Name:        name,
				Description: description,
				Quantity:    quantity,
				Ingredients: make([]CustomDishIngredient, 0),
			})
			index = len(dishes) - 1
			indexByID[dishesID] = index
		}

		if !ingredient.Valid {
			continue
		}

		item := CustomDishIngredient{
			Name:         ingredient.String,
			QuantityText: quantityText.String,
		}
		if ingredientID.Valid {
			value := ingredientID.Int64
			item.IngredientID = &value
		}
		dishes[index].Ingredients = append(dishes[index].Ingredients, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate custom dishes: %w", err)
	}

	return dishes, nil
}

func loadOrderIngredients(db *sql.DB, orderID int64) ([]OrderIngredient, error) {
	// Ингредиенты уже сохранены снимком в order_ingredients и объединяются
	// только между позициями этого заказа. Галочки покупателя живут в
	// отдельной таблице и не меняют сам снимок заказа.
	rows, err := db.Query(
		`SELECT oi.ingredient_name, oi.unit, oi.quantity,
		        CASE WHEN checks.id IS NULL THEN 0 ELSE 1 END
		FROM order_ingredients oi
		JOIN order_items items ON items.id = oi.order_item_id
		LEFT JOIN order_ingredient_checks checks
			ON checks.order_id = items.order_id
			AND checks.ingredient_name = oi.ingredient_name
			AND checks.unit = oi.unit
		WHERE items.order_id = ?`,
		orderID,
	)
	if err != nil {
		return nil, fmt.Errorf("get order ingredients: %w", err)
	}
	defer rows.Close()

	type ingredientKey struct {
		name string
		unit string
	}

	type ingredientTotal struct {
		quantity float64
		checked  bool
	}

	ingredientTotals := make(map[ingredientKey]ingredientTotal)

	for rows.Next() {
		var ingredient OrderIngredient
		var checked int

		if err := rows.Scan(
			&ingredient.Name,
			&ingredient.Unit,
			&ingredient.Quantity,
			&checked,
		); err != nil {
			return nil, fmt.Errorf("read order ingredient: %w", err)
		}

		key := ingredientKey{
			name: ingredient.Name,
			unit: ingredient.Unit,
		}

		total := ingredientTotals[key]
		total.quantity += ingredient.Quantity
		total.checked = total.checked || checked != 0
		ingredientTotals[key] = total
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate order ingredients: %w", err)
	}

	ingredients := make([]OrderIngredient, 0, len(ingredientTotals))
	for key, total := range ingredientTotals {
		ingredients = append(ingredients, OrderIngredient{
			Name:     key.name,
			Unit:     key.unit,
			Quantity: total.quantity,
			Checked:  total.checked,
		})
	}

	return ingredients, nil
}

// SetOrderComment updates the comment saved with a placed order. The order
// token is the only credential, matching the public order page and the shared
// ingredient-check state: anyone holding the secret link can edit it.
func (s *Service) SetOrderComment(token, comment string) error {
	comment = strings.TrimSpace(comment)

	if token == "" {
		return ErrOrderNotFound
	}
	if utf8.RuneCountInString(comment) > MaxCommentLength {
		return ErrCommentTooLong
	}

	tokenHash := sha256.Sum256([]byte(token))
	hash := fmt.Sprintf("%x", tokenHash)

	var orderID int64
	err := s.DB.QueryRow(
		`SELECT id FROM orders WHERE token_hash = ?`,
		hash,
	).Scan(&orderID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrOrderNotFound
	}
	if err != nil {
		return fmt.Errorf("get order for comment update: %w", err)
	}

	result, err := s.DB.Exec(
		`UPDATE orders SET comment = ? WHERE id = ?`,
		comment,
		orderID,
	)
	if err != nil {
		return fmt.Errorf("update order comment: %w", err)
	}

	updated, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check updated order comment: %w", err)
	}
	if updated == 0 {
		return ErrOrderNotFound
	}

	return nil
}

// SetIngredientChecked stores a shopping mark shared by every device that
// opens the order link. The order token is the only credential, matching the
// public order page itself.
func (s *Service) SetIngredientChecked(token, name, unit string, checked bool) error {
	name = strings.TrimSpace(name)
	unit = strings.TrimSpace(unit)

	if token == "" || name == "" || unit == "" {
		return ErrIngredientNotFound
	}

	tokenHash := sha256.Sum256([]byte(token))
	hash := fmt.Sprintf("%x", tokenHash)

	var orderID int64
	err := s.DB.QueryRow(
		`SELECT id FROM orders WHERE token_hash = ?`,
		hash,
	).Scan(&orderID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrOrderNotFound
	}
	if err != nil {
		return fmt.Errorf("get order for ingredient check: %w", err)
	}

	var exists int
	err = s.DB.QueryRow(
		`SELECT 1
		FROM order_ingredients oi
		JOIN order_items items ON items.id = oi.order_item_id
		WHERE items.order_id = ?
		  AND oi.ingredient_name = ?
		  AND oi.unit = ?
		LIMIT 1`,
		orderID,
		name,
		unit,
	).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrIngredientNotFound
	}
	if err != nil {
		return fmt.Errorf("get order ingredient for check: %w", err)
	}

	if !checked {
		if _, err := s.DB.Exec(
			`DELETE FROM order_ingredient_checks
			WHERE order_id = ? AND ingredient_name = ? AND unit = ?`,
			orderID,
			name,
			unit,
		); err != nil {
			return fmt.Errorf("clear order ingredient check: %w", err)
		}
		return nil
	}

	if _, err := s.DB.Exec(
		`INSERT INTO order_ingredient_checks (order_id, ingredient_name, unit)
		VALUES (?, ?, ?)
		ON CONFLICT(order_id, ingredient_name, unit) DO NOTHING`,
		orderID,
		name,
		unit,
	); err != nil {
		return fmt.Errorf("save order ingredient check: %w", err)
	}

	return nil
}

func (s *Service) GetOrders(limit, offset int, query string) ([]AdminOrder, error) {
	query = strings.TrimSpace(query)

	sqlQuery := `
		SELECT
			o.id,
			o.created_at,
			o.customer_name,
			o.customer_phone,
			o.token,
			o.show_prices,
			o.currency,
			CASE
				WHEN o.show_prices = 0 THEN NULL
				WHEN o.total IS NOT NULL THEN o.total
				WHEN COUNT(oi.id) > COUNT(oi.unit_price) THEN NULL
				ELSE COALESCE(SUM(COALESCE(oi.line_total, oi.unit_price * oi.quantity)), 0)
			END AS total,
			COUNT(oi.id) AS item_count
		FROM orders o
		LEFT JOIN order_items oi ON oi.order_id = o.id
	`

	args := make([]interface{}, 0, 4)

	if query != "" {
		pattern := "%" + query + "%"
		conditions := []string{
			"o.customer_phone LIKE ?",
			"o.customer_name LIKE ?",
		}
		args = append(args, pattern, pattern)

		// New orders are stored as E.164, while older orders may still contain
		// spaces, dashes or brackets. Comparing digits as well keeps phone
		// search working for both formats without rewriting historical rows.
		if isPhoneSearch(query) {
			if digits := phoneDigits(query); digits != "" {
				conditions = append(conditions, normalizedPhoneColumn+` LIKE ?`)
				args = append(args, "%"+digits+"%")
			}
		}

		sqlQuery += ` WHERE (` + strings.Join(conditions, " OR ") + `)`
	}

	sqlQuery += `
		GROUP BY o.id
		ORDER BY o.id DESC
		LIMIT ? OFFSET ?
	`
	args = append(args, limit, offset)

	rows, err := s.DB.Query(sqlQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("get orders: %w", err)
	}
	defer rows.Close()

	orders := make([]AdminOrder, 0)

	for rows.Next() {
		var order AdminOrder
		var total sql.NullInt64
		var showPrices int

		err := rows.Scan(
			&order.OrderID,
			&order.CreatedAt,
			&order.CustomerName,
			&order.CustomerPhone,
			&order.Token,
			&showPrices,
			&order.Currency,
			&total,
			&order.ItemCount,
		)
		if err != nil {
			return nil, fmt.Errorf("scan order: %w", err)
		}

		order.ShowPrices = showPrices != 0

		if total.Valid {
			value := total.Int64
			order.Total = &value
		}

		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate orders: %w", err)
	}

	return orders, nil
}

func (s *Service) DeleteOrder(id int64) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return fmt.Errorf("begin order deletion transaction: %w", err)
	}
	defer tx.Rollback()

	var exists int
	err = tx.QueryRow(`SELECT 1 FROM orders WHERE id = ?`, id).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrOrderNotFound
	}
	if err != nil {
		return fmt.Errorf("check order: %w", err)
	}

	// Удаляем сначала зависимые записи: ингредиенты -> позиции -> заказ.
	if _, err := tx.Exec(`
		DELETE FROM order_ingredient_checks
		WHERE order_id = ?
	`, id); err != nil {
		return fmt.Errorf("delete order ingredient checks: %w", err)
	}

	if _, err := tx.Exec(`
		DELETE FROM order_ingredients
		WHERE order_item_id IN (
			SELECT id FROM order_items WHERE order_id = ?
		)
	`, id); err != nil {
		return fmt.Errorf("delete order ingredients: %w", err)
	}

	if _, err := tx.Exec(`DELETE FROM order_items WHERE order_id = ?`, id); err != nil {
		return fmt.Errorf("delete order items: %w", err)
	}

	// Customer-authored rows are independent from order_items. Delete the
	// ingredient snapshots first, then the custom dishes themselves.
	if _, err := tx.Exec(`
		DELETE FROM order_custom_dish_ingredients
		WHERE custom_dish_id IN (
			SELECT id FROM order_custom_dishes WHERE order_id = ?
		)
	`, id); err != nil {
		return fmt.Errorf("delete custom dish ingredients: %w", err)
	}

	if _, err := tx.Exec(`DELETE FROM order_custom_dishes WHERE order_id = ?`, id); err != nil {
		return fmt.Errorf("delete custom dishes: %w", err)
	}

	result, err := tx.Exec(`DELETE FROM orders WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete order: %w", err)
	}

	deleted, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted order: %w", err)
	}
	if deleted == 0 {
		return ErrOrderNotFound
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit order deletion transaction: %w", err)
	}

	return nil
}

func (s *Service) GetAdminOrder(id int64) (AdminOrderResponse, error) {
	var order AdminOrderResponse

	var storedTotal sql.NullInt64
	var showPrices int

	err := s.DB.QueryRow(`
		SELECT id, created_at, customer_name, customer_phone, buyer, comment, token,
		       show_prices, currency, total
		FROM orders
		WHERE id = ?
	`, id).Scan(
		&order.OrderID,
		&order.CreatedAt,
		&order.CustomerName,
		&order.CustomerPhone,
		&order.Buyer,
		&order.Comment,
		&order.Token,
		&showPrices,
		&order.Currency,
		&storedTotal,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return AdminOrderResponse{}, ErrOrderNotFound
		}
		return AdminOrderResponse{}, fmt.Errorf("get order: %w", err)
	}

	order.ShowPrices = showPrices != 0

	items, computedTotal, err := loadOrderItems(s.DB, order.OrderID, order.ShowPrices)
	if err != nil {
		return AdminOrderResponse{}, err
	}
	order.Items = items

	if order.ShowPrices {
		if storedTotal.Valid {
			value := storedTotal.Int64
			order.Total = &value
		} else {
			order.Total = computedTotal
		}
	}

	ingredients, err := loadOrderIngredients(s.DB, order.OrderID)
	if err != nil {
		return AdminOrderResponse{}, err
	}
	order.Ingredients = ingredients

	customDishes, err := loadCustomDishes(s.DB, order.OrderID)
	if err != nil {
		return AdminOrderResponse{}, err
	}
	order.CustomDishes = customDishes

	return order, nil
}
