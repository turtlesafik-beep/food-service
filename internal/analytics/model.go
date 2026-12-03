package analytics

// Period is an inclusive range of restaurant calendar dates. Dates are
// formatted as YYYY-MM-DD in the same time zone used by order exports.
type Period struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

// CurrencyMetrics describes trustworthy order amounts in one currency.
// AverageCheck is nil when there are no orders with a known total.
type CurrencyMetrics struct {
	Currency        string `json:"currency"`
	Orders          int64  `json:"orders"`
	OrdersWithTotal int64  `json:"orders_with_total"`
	Total           int64  `json:"total"`
	AverageCheck    *int64 `json:"average_check"`
}

// Metrics is the summary of the selected period. Total and AverageCheck only
// cover orders in the site currency; orders in other currencies are reported
// through OtherCurrencyOrders and CurrencyBreakdown.
type Metrics struct {
	Orders              int64             `json:"orders"`
	Total               int64             `json:"total"`
	AverageCheck        *int64            `json:"average_check"`
	Portions            float64           `json:"portions"`
	OrdersWithTotal     int64             `json:"orders_with_total"`
	UnknownTotalOrders  int64             `json:"unknown_total_orders"`
	OtherCurrencyOrders int64             `json:"other_currency_orders"`
	CurrencyBreakdown   []CurrencyMetrics `json:"currency_breakdown"`
}

// DayPoint is one calendar day of the orders/amount chart. Total is expressed
// in the site currency.
type DayPoint struct {
	Date   string `json:"date"`
	Orders int64  `json:"orders"`
	Total  int64  `json:"total"`
}

// DishStat is one row of the popular-dishes ranking.
type DishStat struct {
	DishName string  `json:"dish_name"`
	Portions float64 `json:"portions"`
	Orders   int64   `json:"orders"`
}

// RecentOrder is a compact order row for the dashboard. Total is nil when the
// historical order has no trustworthy amount.
type RecentOrder struct {
	OrderID       int64   `json:"order_id"`
	CreatedAt     string  `json:"created_at"`
	CustomerName  string  `json:"customer_name"`
	CustomerPhone string  `json:"customer_phone"`
	Currency      string  `json:"currency"`
	Total         *int64  `json:"total"`
	ItemCount     int64   `json:"item_count"`
	PortionCount  float64 `json:"portion_count"`
}

// Overview is the complete payload of the admin dashboard.
type Overview struct {
	Days           int           `json:"days"`
	Currency       string        `json:"currency"`
	Period         Period        `json:"period"`
	PreviousPeriod Period        `json:"previous_period"`
	Current        Metrics       `json:"current"`
	Previous       Metrics       `json:"previous"`
	Series         []DayPoint    `json:"series"`
	TopDishes      []DishStat    `json:"top_dishes"`
	RecentOrders   []RecentOrder `json:"recent_orders"`
}
