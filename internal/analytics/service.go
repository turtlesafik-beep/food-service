package analytics

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"time"
	_ "time/tzdata"

	"food-service/internal/settings"
)

const (
	// The admin dashboard uses the same restaurant time zone as the order
	// export so a day means the same thing everywhere in the application.
	overviewTimeZone = "America/Argentina/Buenos_Aires"

	timestampLayout = "2006-01-02 15:04:05"
	dateLayout      = "2006-01-02"

	recentOrdersLimit   = 6
	topDishesLimit      = 6
	defaultOverviewDays = 30
)

var allowedDays = map[int]bool{
	7:  true,
	30: true,
	90: true,
}

// ValidDays reports whether the dashboard supports a period length.
func ValidDays(days int) bool {
	return allowedDays[days]
}

// DefaultDays is the period shown when the request does not select one.
func DefaultDays() int {
	return defaultOverviewDays
}

// Service reads order statistics. Now is optional and exists so tests can pin
// the current restaurant date.
type Service struct {
	DB  *sql.DB
	Now func() time.Time
}

// orderTotalsCTE builds one trustworthy total per order. The logic mirrors the
// admin orders list: a hidden price or at least one unknown item price makes
// the order total unknown instead of zero. This CTE is always constrained by
// the created_at range before aggregation, so it only touches the selected
// period.
const orderTotalsCTE = `
	WITH order_totals AS (
		SELECT
			o.id,
			o.created_at,
			o.customer_name,
			o.customer_phone,
			o.currency,
			CASE
				WHEN o.show_prices = 0 THEN NULL
				WHEN o.total IS NOT NULL THEN o.total
				WHEN COUNT(oi.id) > COUNT(oi.unit_price) THEN NULL
				ELSE COALESCE(SUM(COALESCE(oi.line_total, oi.unit_price * oi.quantity)), 0)
			END AS total,
			COUNT(oi.id) AS item_count,
			COALESCE(SUM(oi.quantity), 0) AS portion_count
		FROM orders o
		LEFT JOIN order_items oi ON oi.order_id = o.id
		WHERE o.created_at >= ? AND o.created_at < ?
		GROUP BY o.id
	)
`

// Overview computes every dashboard block for the requested number of days.
// The selected period includes today and the preceding days.
func (s *Service) Overview(days int) (Overview, error) {
	if !ValidDays(days) {
		return Overview{}, fmt.Errorf("unsupported overview period: %d days", days)
	}

	location, err := time.LoadLocation(overviewTimeZone)
	if err != nil {
		return Overview{}, fmt.Errorf("load overview time zone %q: %w", overviewTimeZone, err)
	}

	now := time.Now()
	if s.Now != nil {
		now = s.Now()
	}
	now = now.In(location)

	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, location)
	start := today.AddDate(0, 0, -(days - 1))
	endExclusive := today.AddDate(0, 0, 1)
	previousStart := start.AddDate(0, 0, -days)
	previousEndExclusive := start

	currency, err := s.siteCurrency()
	if err != nil {
		return Overview{}, err
	}

	current, err := s.loadMetrics(
		utcBound(start),
		utcBound(endExclusive),
		currency,
	)
	if err != nil {
		return Overview{}, err
	}

	previous, err := s.loadMetrics(
		utcBound(previousStart),
		utcBound(previousEndExclusive),
		currency,
	)
	if err != nil {
		return Overview{}, err
	}

	series, err := s.loadSeries(
		start,
		today,
		utcBound(start),
		utcBound(endExclusive),
		sqliteOffset(location, now),
		currency,
	)
	if err != nil {
		return Overview{}, err
	}

	topDishes, err := s.loadTopDishes(
		utcBound(start),
		utcBound(endExclusive),
	)
	if err != nil {
		return Overview{}, err
	}

	recentOrders, err := s.loadRecentOrders(
		utcBound(start),
		utcBound(endExclusive),
	)
	if err != nil {
		return Overview{}, err
	}

	return Overview{
		Days:     days,
		Currency: currency,
		Period: Period{
			Start: start.Format(dateLayout),
			End:   today.Format(dateLayout),
		},
		PreviousPeriod: Period{
			Start: previousStart.Format(dateLayout),
			End:   previousEndExclusive.AddDate(0, 0, -1).Format(dateLayout),
		},
		Current:      current,
		Previous:     previous,
		Series:       series,
		TopDishes:    topDishes,
		RecentOrders: recentOrders,
	}, nil
}

func (s *Service) siteCurrency() (string, error) {
	var currency string
	err := s.DB.QueryRow(`SELECT currency FROM site_settings WHERE id = 1`).Scan(&currency)
	if errors.Is(err, sql.ErrNoRows) {
		return settings.DefaultCurrency, nil
	}
	if err != nil {
		return "", fmt.Errorf("get site currency for overview: %w", err)
	}
	return settings.NormalizeCurrency(currency), nil
}

func (s *Service) loadMetrics(startBound, endBound, currency string) (Metrics, error) {
	rows, err := s.DB.Query(orderTotalsCTE+`
		SELECT
			currency,
			COUNT(*) AS orders,
			COALESCE(SUM(portion_count), 0) AS portions,
			COALESCE(SUM(CASE WHEN total IS NOT NULL THEN 1 ELSE 0 END), 0) AS orders_with_total,
			COALESCE(SUM(CASE WHEN total IS NOT NULL THEN total ELSE 0 END), 0) AS total,
			COALESCE(SUM(CASE WHEN total IS NULL THEN 1 ELSE 0 END), 0) AS unknown_total_orders
		FROM order_totals
		GROUP BY currency
		ORDER BY COUNT(*) DESC, currency
	`, startBound, endBound)
	if err != nil {
		return Metrics{}, fmt.Errorf("get overview metrics: %w", err)
	}
	defer rows.Close()

	metrics := Metrics{
		CurrencyBreakdown: make([]CurrencyMetrics, 0),
	}

	for rows.Next() {
		var (
			rowCurrency string
			orders      int64
			portions    float64
			withTotal   int64
			total       int64
			unknown     int64
		)

		if err := rows.Scan(
			&rowCurrency,
			&orders,
			&portions,
			&withTotal,
			&total,
			&unknown,
		); err != nil {
			return Metrics{}, fmt.Errorf("scan overview metrics: %w", err)
		}

		average := averageCheck(total, withTotal)
		metrics.CurrencyBreakdown = append(metrics.CurrencyBreakdown, CurrencyMetrics{
			Currency:        rowCurrency,
			Orders:          orders,
			OrdersWithTotal: withTotal,
			Total:           total,
			AverageCheck:    average,
		})

		metrics.Orders += orders
		metrics.Portions += portions

		if rowCurrency == currency {
			metrics.Total = total
			metrics.OrdersWithTotal = withTotal
			metrics.UnknownTotalOrders = unknown
			metrics.AverageCheck = average
		} else {
			metrics.OtherCurrencyOrders += orders
		}
	}

	if err := rows.Err(); err != nil {
		return Metrics{}, fmt.Errorf("iterate overview metrics: %w", err)
	}

	return metrics, nil
}

func (s *Service) loadSeries(
	start, end time.Time,
	startBound, endBound, offset, currency string,
) ([]DayPoint, error) {
	rows, err := s.DB.Query(orderTotalsCTE+`
		SELECT
			strftime('%Y-%m-%d', datetime(created_at, ?)) AS day,
			COUNT(*) AS orders,
			COALESCE(SUM(CASE WHEN currency = ? THEN total ELSE 0 END), 0) AS total
		FROM order_totals
		GROUP BY day
		ORDER BY day
	`, startBound, endBound, offset, currency)
	if err != nil {
		return nil, fmt.Errorf("get overview series: %w", err)
	}
	defer rows.Close()

	type dayTotals struct {
		orders int64
		total  int64
	}

	totals := make(map[string]dayTotals)
	for rows.Next() {
		var (
			day    string
			orders int64
			total  int64
		)
		if err := rows.Scan(&day, &orders, &total); err != nil {
			return nil, fmt.Errorf("scan overview series: %w", err)
		}
		totals[day] = dayTotals{orders: orders, total: total}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate overview series: %w", err)
	}

	series := make([]DayPoint, 0, int(end.Sub(start).Hours()/24)+1)
	for day := start; !day.After(end); day = day.AddDate(0, 0, 1) {
		key := day.Format(dateLayout)
		point := DayPoint{Date: key}
		if value, ok := totals[key]; ok {
			point.Orders = value.orders
			point.Total = value.total
		}
		series = append(series, point)
	}

	return series, nil
}

func (s *Service) loadTopDishes(startBound, endBound string) ([]DishStat, error) {
	// Group by the dish id when it still exists so historical renames and
	// translated names count as one dish. Deleted dishes have their id cleared
	// from order_items, so their frozen snapshot name becomes the key.
	rows, err := s.DB.Query(`
		SELECT
			COALESCE(MAX(d.name), MAX(oi.dish_name)) AS dish_name,
			COALESCE(SUM(oi.quantity), 0) AS portions,
			COUNT(DISTINCT oi.order_id) AS orders
		FROM order_items oi
		JOIN orders o ON o.id = oi.order_id
		LEFT JOIN dishes d ON d.id = oi.dish_id
		WHERE o.created_at >= ? AND o.created_at < ?
		GROUP BY CASE
			WHEN oi.dish_id IS NULL THEN 'name:' || oi.dish_name
			ELSE 'dish:' || oi.dish_id
		END
		ORDER BY portions DESC, dish_name COLLATE NOCASE
		LIMIT ?
	`, startBound, endBound, topDishesLimit)
	if err != nil {
		return nil, fmt.Errorf("get overview top dishes: %w", err)
	}
	defer rows.Close()

	dishes := make([]DishStat, 0, topDishesLimit)
	for rows.Next() {
		var dish DishStat
		if err := rows.Scan(&dish.DishName, &dish.Portions, &dish.Orders); err != nil {
			return nil, fmt.Errorf("scan overview top dish: %w", err)
		}
		dishes = append(dishes, dish)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate overview top dishes: %w", err)
	}

	return dishes, nil
}

func (s *Service) loadRecentOrders(startBound, endBound string) ([]RecentOrder, error) {
	rows, err := s.DB.Query(orderTotalsCTE+`
		SELECT
			id,
			created_at,
			customer_name,
			customer_phone,
			currency,
			total,
			item_count,
			portion_count
		FROM order_totals
		ORDER BY created_at DESC, id DESC
		LIMIT ?
	`, startBound, endBound, recentOrdersLimit)
	if err != nil {
		return nil, fmt.Errorf("get overview recent orders: %w", err)
	}
	defer rows.Close()

	orders := make([]RecentOrder, 0, recentOrdersLimit)
	for rows.Next() {
		var (
			order RecentOrder
			total sql.NullInt64
		)
		if err := rows.Scan(
			&order.OrderID,
			&order.CreatedAt,
			&order.CustomerName,
			&order.CustomerPhone,
			&order.Currency,
			&total,
			&order.ItemCount,
			&order.PortionCount,
		); err != nil {
			return nil, fmt.Errorf("scan overview recent order: %w", err)
		}
		if total.Valid {
			value := total.Int64
			order.Total = &value
		}
		orders = append(orders, order)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate overview recent orders: %w", err)
	}

	return orders, nil
}

func averageCheck(total, orders int64) *int64 {
	if orders <= 0 {
		return nil
	}
	value := int64(math.Round(float64(total) / float64(orders)))
	return &value
}

func utcBound(value time.Time) string {
	return value.UTC().Format(timestampLayout)
}

// sqliteOffset returns an explicit UTC offset modifier for SQLite's datetime()
// so grouped days use restaurant calendar dates instead of UTC dates.
func sqliteOffset(location *time.Location, at time.Time) string {
	_, seconds := at.In(location).Zone()
	sign := "+"
	if seconds < 0 {
		sign = "-"
		seconds = -seconds
	}
	return fmt.Sprintf("%s%02d:%02d", sign, seconds/3600, (seconds%3600)/60)
}
