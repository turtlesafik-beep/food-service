package orders

// Public order limits. They are enforced on the server before an order is
// written to the database; the browser values are only a convenience.
const (
	MaxOrderRequestBytes  = 1 << 20 // 1 MiB
	MaxOrderItems         = 500
	MaxItemQuantity       = 1000
	MaxCustomerNameLength = 100
	MaxCommentLength      = 1000

	// Customer-authored dishes are optional and independent from the catalog.
	// Their limits are deliberately smaller because they are typed by hand.
	MaxCustomDishes                 = 20
	MaxCustomDishIngredients        = 30
	MaxCustomDishNameLength         = 200
	MaxCustomDishDescriptionLength  = 1000
	MaxCustomDishQuantity           = 100
	MaxCustomDishIngredientName     = 200
	MaxCustomDishIngredientQuantity = 100
)

// Buyer selection is frozen with the order. An empty value is only possible
// for orders created before this question existed.
const (
	BuyerSelf    = "self"
	BuyerCompany = "company"
)

type CreateOrderRequest struct {
	CustomerName  string            `json:"customer_name"`
	CustomerPhone string            `json:"customer_phone"`
	Buyer         string            `json:"buyer"`
	Comment       string            `json:"comment"`
	Items         []OrderItemInput  `json:"items"`
	CustomDishes  []CustomDishInput `json:"custom_dishes"`
}

type OrderItemInput struct {
	DishID   int64 `json:"dish_id"`
	Quantity int   `json:"quantity"`
}

type CustomDishInput struct {
	Name        string                      `json:"name"`
	Description string                      `json:"description"`
	Quantity    int                         `json:"quantity"`
	Ingredients []CustomDishIngredientInput `json:"ingredients"`
}

type CustomDishIngredientInput struct {
	// IngredientID links an ingredient selected from the catalog. Zero means
	// the customer typed a name that does not exist in the catalog.
	IngredientID int64  `json:"ingredient_id"`
	Name         string `json:"name"`
	QuantityText string `json:"quantity_text"`
}

type CreateOrderResult struct {
	OrderID int64  `json:"order_id"`
	Token   string `json:"token"`
}

type OrderResponse struct {
	OrderID     int64             `json:"order_id"`
	CreatedAt   string            `json:"created_at"`
	Buyer       string            `json:"buyer"`
	Comment     string            `json:"comment"`
	ShowPrices  bool              `json:"show_prices"`
	Currency    string            `json:"currency"`
	Items       []OrderItem       `json:"items"`
	Ingredients []OrderIngredient `json:"ingredients"`
	// CustomDishes is a separate snapshot. Its portions, ingredients and text
	// never participate in the regular item totals or shopping-list statistics.
	CustomDishes []CustomDish `json:"custom_dishes"`
	// Total is frozen with the order. It is nil when prices were hidden at
	// checkout or at least one ordered dish had no known price. A nil total
	// must never be rendered as zero.
	Total *int64 `json:"total"`
}

type OrderItem struct {
	DishName    string `json:"dish_name"`
	Description string `json:"description"`
	WeightGrams *int   `json:"weight_grams"`
	Quantity    int    `json:"quantity"`
	// UnitPrice and LineTotal are nil when the dish had no known price when
	// the order was placed, or when prices were hidden at checkout.
	UnitPrice *int64 `json:"unit_price"`
	LineTotal *int64 `json:"line_total"`
}

type OrderIngredient struct {
	Name     string  `json:"name"`
	Unit     string  `json:"unit"`
	Quantity float64 `json:"quantity"`
	// Checked is shared shopping state stored separately from the immutable
	// order snapshot. Everyone opening the order link sees the same marks.
	Checked bool `json:"checked"`
}

// CustomDish is a customer-authored dish snapshot. It deliberately has no
// price fields: custom dishes never affect the order total.
type CustomDish struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Quantity    int                    `json:"quantity"`
	Ingredients []CustomDishIngredient `json:"ingredients"`
}

type CustomDishIngredient struct {
	// IngredientID is kept only when the ingredient was selected from the
	// catalog. It may become NULL if the catalog row is deleted later.
	IngredientID *int64 `json:"ingredient_id,omitempty"`
	// Name is the frozen display name; QuantityText is the customer's free-form
	// amount such as "300 г" or "по вкусу".
	Name         string `json:"name"`
	QuantityText string `json:"quantity_text"`
}

type UpdateIngredientCheckRequest struct {
	Name    string `json:"name"`
	Unit    string `json:"unit"`
	Checked bool   `json:"checked"`
}

type UpdateOrderCommentRequest struct {
	Comment string `json:"comment"`
}

type AdminOrder struct {
	OrderID       int64  `json:"order_id"`
	CreatedAt     string `json:"created_at"`
	CustomerName  string `json:"customer_name"`
	CustomerPhone string `json:"customer_phone"`
	Token         string `json:"token"`
	ItemCount     int    `json:"item_count"`
	ShowPrices    bool   `json:"show_prices"`
	Currency      string `json:"currency"`
	Total         *int64 `json:"total"`
}

type AdminOrderResponse struct {
	OrderID       int64             `json:"order_id"`
	CreatedAt     string            `json:"created_at"`
	CustomerName  string            `json:"customer_name"`
	CustomerPhone string            `json:"customer_phone"`
	Buyer         string            `json:"buyer"`
	Comment       string            `json:"comment"`
	Token         string            `json:"token"`
	ShowPrices    bool              `json:"show_prices"`
	Currency      string            `json:"currency"`
	Items         []OrderItem       `json:"items"`
	Ingredients   []OrderIngredient `json:"ingredients"`
	CustomDishes  []CustomDish      `json:"custom_dishes"`
	Total         *int64            `json:"total"`
}
