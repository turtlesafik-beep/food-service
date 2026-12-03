package analytics

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"food-service/internal/database"
)

func newTestService(t *testing.T) (*Service, *sql.DB) {
	t.Helper()

	db, err := sql.Open(
		"sqlite",
		"file:"+filepath.Join(t.TempDir(), "analytics.db")+"?_pragma=foreign_keys(1)",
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

	location, err := time.LoadLocation(overviewTimeZone)
	if err != nil {
		t.Fatalf("load test time zone: %v", err)
	}
	now := time.Date(2026, 3, 15, 12, 0, 0, 0, location)

	return &Service{
		DB: db,
		Now: func() time.Time {
			return now
		},
	}, db
}

func insertTestOrder(
	t *testing.T,
	db *sql.DB,
	createdAt string,
	currency string,
	showPrices bool,
	total any,
) int64 {
	t.Helper()

	showPricesValue := 1
	if !showPrices {
		showPricesValue = 0
	}

	result, err := db.Exec(`
		INSERT INTO orders (
			token_hash, created_at, show_prices, currency, total
		) VALUES (lower(hex(randomblob(16))), ?, ?, ?, ?)
	`, createdAt, showPricesValue, currency, total)
	if err != nil {
		t.Fatalf("insert test order at %s: %v", createdAt, err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("get test order id: %v", err)
	}
	return id
}

func insertTestItem(
	t *testing.T,
	db *sql.DB,
	orderID int64,
	dishName string,
	quantity float64,
	unitPrice any,
	lineTotal any,
) {
	t.Helper()
	insertTestItemForDish(t, db, orderID, nil, dishName, quantity, unitPrice, lineTotal)
}

func insertTestItemForDish(
	t *testing.T,
	db *sql.DB,
	orderID int64,
	dishID any,
	dishName string,
	quantity float64,
	unitPrice any,
	lineTotal any,
) {
	t.Helper()

	if _, err := db.Exec(`
		INSERT INTO order_items (
			order_id, dish_id, dish_name, quantity, unit_price, line_total
		) VALUES (?, ?, ?, ?, ?, ?)
	`, orderID, dishID, dishName, quantity, unitPrice, lineTotal); err != nil {
		t.Fatalf("insert test order item %q: %v", dishName, err)
	}
}

func TestOverviewAggregatesPeriodsCurrenciesAndUnknownTotals(t *testing.T) {
	service, db := newTestService(t)

	if _, err := db.Exec(`UPDATE site_settings SET currency = 'USD' WHERE id = 1`); err != nil {
		t.Fatalf("set site currency: %v", err)
	}

	// Current period: 9–15 March 2026 in Buenos Aires.
	order1 := insertTestOrder(t, db, "2026-03-14 15:00:00", "USD", true, 1000)
	insertTestItem(t, db, order1, "Борщ", 2, 400, 800)

	// 23:30 on 14 March locally, so it belongs to the 14th, not the 15th.
	order2 := insertTestOrder(t, db, "2026-03-15 02:30:00", "USD", true, nil)
	insertTestItem(t, db, order2, "Борщ", 1, 300, nil)

	// 00:00 on 15 March locally.
	order3 := insertTestOrder(t, db, "2026-03-15 03:00:00", "RUB", true, 5000)
	insertTestItem(t, db, order3, "Плов", 4, 1250, 5000)

	// 23:00 on 15 March locally, but prices were hidden at checkout.
	order4 := insertTestOrder(t, db, "2026-03-16 02:00:00", "USD", false, nil)
	insertTestItem(t, db, order4, "Салат", 1, 700, 700)

	// 00:00 on 16 March locally: outside the selected period.
	outside := insertTestOrder(t, db, "2026-03-16 03:00:00", "USD", true, 9999)
	insertTestItem(t, db, outside, "Вне периода", 10, 999, 9990)

	// Previous period contains only the 8 March order.
	previous := insertTestOrder(t, db, "2026-03-08 15:00:00", "USD", true, 500)
	insertTestItem(t, db, previous, "Борщ", 1, 500, 500)

	// 23:59 on 1 March locally: before the previous period starts.
	beforePrevious := insertTestOrder(t, db, "2026-03-02 02:59:59", "USD", true, 200)
	insertTestItem(t, db, beforePrevious, "Старое блюдо", 1, 200, 200)

	overview, err := service.Overview(7)
	if err != nil {
		t.Fatalf("get overview: %v", err)
	}

	if overview.Currency != "USD" {
		t.Fatalf("currency = %q, want USD", overview.Currency)
	}
	if overview.Period.Start != "2026-03-09" || overview.Period.End != "2026-03-15" {
		t.Fatalf("period = %#v, want 2026-03-09..2026-03-15", overview.Period)
	}
	if overview.PreviousPeriod.Start != "2026-03-02" || overview.PreviousPeriod.End != "2026-03-08" {
		t.Fatalf("previous period = %#v, want 2026-03-02..2026-03-08", overview.PreviousPeriod)
	}

	current := overview.Current
	if current.Orders != 4 {
		t.Errorf("current orders = %d, want 4", current.Orders)
	}
	if current.Total != 1300 {
		t.Errorf("current total = %d, want 1300", current.Total)
	}
	if current.OrdersWithTotal != 2 {
		t.Errorf("current orders with total = %d, want 2", current.OrdersWithTotal)
	}
	if current.UnknownTotalOrders != 1 {
		t.Errorf("current unknown totals = %d, want 1", current.UnknownTotalOrders)
	}
	if current.OtherCurrencyOrders != 1 {
		t.Errorf("current other currency orders = %d, want 1", current.OtherCurrencyOrders)
	}
	if current.Portions != 8 {
		t.Errorf("current portions = %v, want 8", current.Portions)
	}
	if current.AverageCheck == nil || *current.AverageCheck != 650 {
		t.Errorf("current average check = %v, want 650", current.AverageCheck)
	}
	if len(current.CurrencyBreakdown) != 2 {
		t.Fatalf("currency breakdown length = %d, want 2", len(current.CurrencyBreakdown))
	}

	usd := findCurrency(t, current.CurrencyBreakdown, "USD")
	if usd.Orders != 3 || usd.OrdersWithTotal != 2 || usd.Total != 1300 {
		t.Errorf("USD breakdown = %#v, want 3 orders / 2 known / 1300 total", usd)
	}
	rub := findCurrency(t, current.CurrencyBreakdown, "RUB")
	if rub.Orders != 1 || rub.Total != 5000 {
		t.Errorf("RUB breakdown = %#v, want 1 order / 5000 total", rub)
	}

	previousMetrics := overview.Previous
	if previousMetrics.Orders != 1 || previousMetrics.Total != 500 {
		t.Errorf("previous metrics = %#v, want 1 order / 500 total", previousMetrics)
	}
	if previousMetrics.Portions != 1 {
		t.Errorf("previous portions = %v, want 1", previousMetrics.Portions)
	}
	if previousMetrics.AverageCheck == nil || *previousMetrics.AverageCheck != 500 {
		t.Errorf("previous average check = %v, want 500", previousMetrics.AverageCheck)
	}

	if len(overview.Series) != 7 {
		t.Fatalf("series length = %d, want 7", len(overview.Series))
	}
	if overview.Series[0].Date != "2026-03-09" || overview.Series[6].Date != "2026-03-15" {
		t.Errorf("series boundaries = %s..%s, want 2026-03-09..2026-03-15",
			overview.Series[0].Date, overview.Series[6].Date)
	}
	march14 := overview.Series[5]
	if march14.Orders != 2 || march14.Total != 1300 {
		t.Errorf("14 March point = %#v, want 2 orders / 1300 total", march14)
	}
	march15 := overview.Series[6]
	if march15.Orders != 2 || march15.Total != 0 {
		t.Errorf("15 March point = %#v, want 2 orders / 0 USD total", march15)
	}

	if len(overview.TopDishes) != 3 {
		t.Fatalf("top dishes length = %d, want 3", len(overview.TopDishes))
	}
	if overview.TopDishes[0].DishName != "Плов" || overview.TopDishes[0].Portions != 4 {
		t.Errorf("top dish = %#v, want Плов with 4 portions", overview.TopDishes[0])
	}
	if overview.TopDishes[1].DishName != "Борщ" || overview.TopDishes[1].Portions != 3 {
		t.Errorf("second dish = %#v, want Борщ with 3 portions", overview.TopDishes[1])
	}

	if len(overview.RecentOrders) != 4 {
		t.Fatalf("recent orders length = %d, want 4", len(overview.RecentOrders))
	}
	if overview.RecentOrders[0].OrderID != order4 {
		t.Errorf("most recent order = %d, want %d", overview.RecentOrders[0].OrderID, order4)
	}
	if overview.RecentOrders[0].Total != nil {
		t.Errorf("hidden-price order total = %v, want nil", *overview.RecentOrders[0].Total)
	}
	if overview.RecentOrders[1].OrderID != order3 {
		t.Errorf("second recent order = %d, want %d", overview.RecentOrders[1].OrderID, order3)
	}
	if overview.RecentOrders[2].OrderID != order2 || overview.RecentOrders[2].Total == nil ||
		*overview.RecentOrders[2].Total != 300 {
		t.Errorf("computed order total = %#v, want order %d with total 300",
			overview.RecentOrders[2], order2)
	}
}

func TestOverviewHandlesEmptyDatabase(t *testing.T) {
	service, _ := newTestService(t)

	overview, err := service.Overview(30)
	if err != nil {
		t.Fatalf("get empty overview: %v", err)
	}

	if overview.Current.Orders != 0 || overview.Current.Total != 0 {
		t.Errorf("current metrics = %#v, want zeroes", overview.Current)
	}
	if overview.Current.AverageCheck != nil {
		t.Errorf("empty average check = %v, want nil", *overview.Current.AverageCheck)
	}
	if len(overview.Current.CurrencyBreakdown) != 0 {
		t.Errorf("currency breakdown = %#v, want empty", overview.Current.CurrencyBreakdown)
	}
	if len(overview.Series) != 30 {
		t.Errorf("series length = %d, want 30", len(overview.Series))
	}
	for _, point := range overview.Series {
		if point.Orders != 0 || point.Total != 0 {
			t.Fatalf("non-zero empty series point: %#v", point)
		}
	}
	if len(overview.TopDishes) != 0 || len(overview.RecentOrders) != 0 {
		t.Errorf("empty dashboard lists: dishes=%#v recent=%#v",
			overview.TopDishes, overview.RecentOrders)
	}
}

func TestOverviewGroupsRenamedDishByDishID(t *testing.T) {
	service, db := newTestService(t)

	result, err := db.Exec(`
		INSERT INTO dishes (name, description, price, is_available, menu_type)
		VALUES ('Актуальное блюдо', 'Описание', 500, 1, 'home')
	`)
	if err != nil {
		t.Fatalf("insert dish: %v", err)
	}
	dishID, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("get dish id: %v", err)
	}

	firstOrder := insertTestOrder(t, db, "2026-03-10 15:00:00", "RUB", true, 1000)
	insertTestItemForDish(t, db, firstOrder, dishID, "Старое название", 2, 500, 1000)

	secondOrder := insertTestOrder(t, db, "2026-03-11 15:00:00", "RUB", true, 1500)
	insertTestItemForDish(t, db, secondOrder, dishID, "Новое название", 3, 500, 1500)

	overview, err := service.Overview(7)
	if err != nil {
		t.Fatalf("get overview: %v", err)
	}

	if len(overview.TopDishes) != 1 {
		t.Fatalf("top dishes = %#v, want one combined dish", overview.TopDishes)
	}
	dish := overview.TopDishes[0]
	if dish.DishName != "Актуальное блюдо" {
		t.Errorf("dish name = %q, want current dish name", dish.DishName)
	}
	if dish.Portions != 5 {
		t.Errorf("dish portions = %v, want 5", dish.Portions)
	}
	if dish.Orders != 2 {
		t.Errorf("dish orders = %d, want 2", dish.Orders)
	}
}

func TestOverviewPeriodValidation(t *testing.T) {
	service, _ := newTestService(t)

	for _, days := range []int{0, 1, 14, 31, 120} {
		if _, err := service.Overview(days); err == nil {
			t.Errorf("Overview(%d) returned no error", days)
		}
	}
	for _, days := range []int{7, 30, 90} {
		if !ValidDays(days) {
			t.Errorf("ValidDays(%d) = false, want true", days)
		}
	}
}

func findCurrency(t *testing.T, items []CurrencyMetrics, currency string) CurrencyMetrics {
	t.Helper()

	for _, item := range items {
		if item.Currency == currency {
			return item
		}
	}
	t.Fatalf("currency %s not found in %#v", currency, items)
	return CurrencyMetrics{}
}

func TestSQLiteOffsetFormat(t *testing.T) {
	location, err := time.LoadLocation(overviewTimeZone)
	if err != nil {
		t.Fatalf("load time zone: %v", err)
	}
	got := sqliteOffset(location, time.Date(2026, 3, 15, 12, 0, 0, 0, location))
	if got != "-03:00" {
		t.Fatalf("offset = %q, want -03:00", got)
	}
	if fmt.Sprint(utcBound(time.Date(2026, 3, 9, 0, 0, 0, 0, location))) != "2026-03-09 03:00:00" {
		t.Fatalf("unexpected UTC bound formatting")
	}
}
