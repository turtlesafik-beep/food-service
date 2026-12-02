package orders

import (
	"bytes"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

func seedExportOrder(
	t *testing.T,
	db *sql.DB,
	createdAt string,
	showPrices bool,
	currency string,
	total any,
	customerName string,
) int64 {
	t.Helper()

	result, err := db.Exec(`
		INSERT INTO orders (
			token_hash, customer_name, customer_phone, comment, created_at,
			show_prices, currency, total
		) VALUES (
			lower(hex(randomblob(16))), ?, ?, ?, ?, ?, ?, ?
		)
	`,
		customerName,
		"+70000000000",
		"Комментарий",
		createdAt,
		boolToInt(showPrices),
		currency,
		total,
	)
	if err != nil {
		t.Fatalf("insert export order: %v", err)
	}

	orderID, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("get export order ID: %v", err)
	}

	return orderID
}

func seedExportItem(
	t *testing.T,
	db *sql.DB,
	orderID int64,
	dishName, description string,
	weight any,
	quantity float64,
	unitPrice any,
	lineTotal any,
) int64 {
	t.Helper()

	result, err := db.Exec(`
		INSERT INTO order_items (
			order_id, dish_name, description, weight_grams, quantity,
			unit_price, line_total
		) VALUES (?, ?, ?, ?, ?, ?, ?)
	`,
		orderID,
		dishName,
		description,
		weight,
		quantity,
		unitPrice,
		lineTotal,
	)
	if err != nil {
		t.Fatalf("insert export order item: %v", err)
	}

	itemID, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("get export order item ID: %v", err)
	}

	return itemID
}

func seedExportIngredient(
	t *testing.T,
	db *sql.DB,
	itemID int64,
	name, unit string,
	quantity float64,
) {
	t.Helper()

	if _, err := db.Exec(`
		INSERT INTO order_ingredients (order_item_id, ingredient_name, unit, quantity)
		VALUES (?, ?, ?, ?)
	`, itemID, name, unit, quantity); err != nil {
		t.Fatalf("insert export order ingredient: %v", err)
	}
}

func buildExport(t *testing.T, service *Service, start, end string) (*excelize.File, []byte) {
	t.Helper()

	startDate, err := time.Parse(exportDateLayout, start)
	if err != nil {
		t.Fatalf("parse start date: %v", err)
	}
	endDate, err := time.Parse(exportDateLayout, end)
	if err != nil {
		t.Fatalf("parse end date: %v", err)
	}

	data, err := service.ExportOrdersExcel(startDate, endDate)
	if err != nil {
		t.Fatalf("export orders: %v", err)
	}

	file, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("open exported workbook: %v", err)
	}
	t.Cleanup(func() {
		file.Close()
	})

	return file, data
}

func cellValue(t *testing.T, file *excelize.File, sheet, cell string) string {
	t.Helper()

	value, err := file.GetCellValue(sheet, cell)
	if err != nil {
		t.Fatalf("get %s!%s: %v", sheet, cell, err)
	}
	return value
}

func rawCellValue(t *testing.T, file *excelize.File, sheet, cell string) string {
	t.Helper()

	value, err := file.GetCellValue(sheet, cell, excelize.Options{RawCellValue: true})
	if err != nil {
		t.Fatalf("get raw %s!%s: %v", sheet, cell, err)
	}
	return value
}

func sheetRowCount(t *testing.T, file *excelize.File, sheet string) int {
	t.Helper()

	rows, err := file.GetRows(sheet)
	if err != nil {
		t.Fatalf("get rows of %s: %v", sheet, err)
	}
	return len(rows)
}

func summaryValues(t *testing.T, file *excelize.File) map[string]string {
	t.Helper()

	rows, err := file.GetRows(exportSummarySheet)
	if err != nil {
		t.Fatalf("get summary rows: %v", err)
	}

	values := make(map[string]string)
	for _, row := range rows[1:] {
		if len(row) < 2 {
			continue
		}
		values[row[0]] = row[1]
	}
	return values
}

func TestExportOrdersWorkbookContainsPeriodOrdersAndRows(t *testing.T) {
	service := newTestService(t)

	firstOrderID := seedExportOrder(
		t, service.DB, "2026-11-05 12:30:00", true, "RUB", 700, "Иван",
	)
	borschtID := seedExportItem(
		t, service.DB, firstOrderID, "Борщ", "Наваристый борщ", 250, 2, 300, 600,
	)
	seedExportIngredient(t, service.DB, borschtID, "Свёкла", "g", 200)
	seedExportIngredient(t, service.DB, borschtID, "Вода", "ml", 500)

	breadID := seedExportItem(
		t, service.DB, firstOrderID, "Хлеб", "Домашний хлеб", 50, 1, 100, 100,
	)
	seedExportIngredient(t, service.DB, breadID, "Мука", "g", 50)

	secondOrderID := seedExportOrder(
		t, service.DB, "2026-11-20 09:15:00", true, "USD", 300, "María",
	)
	saladID := seedExportItem(
		t, service.DB, secondOrderID, "Ensalada", "Verde", 180, 3, 100, 300,
	)
	seedExportIngredient(t, service.DB, saladID, "Lechuga", "g", 300)

	beforeOrderID := seedExportOrder(t, service.DB, "2026-10-31 23:59:59", true, "RUB", 100, "До периода")
	afterOrderID := seedExportOrder(t, service.DB, "2026-12-01 03:00:00", true, "RUB", 100, "После периода")

	file, _ := buildExport(t, service, "2026-11-01", "2026-11-30")

	if got := cellValue(t, file, exportOrdersSheet, "A2"); got != strconv.FormatInt(firstOrderID, 10) {
		t.Fatalf("first exported order = %s, want %d", got, firstOrderID)
	}
	if got := cellValue(t, file, exportOrdersSheet, "C2"); got != "Иван" {
		t.Fatalf("customer = %q, want Иван", got)
	}
	if got := rawCellValue(t, file, exportOrdersSheet, "G2"); got != "700" {
		t.Fatalf("order total = %q, want 700", got)
	}
	if got := rawCellValue(t, file, exportOrdersSheet, "H2"); got != "2" {
		t.Fatalf("item count = %q, want 2", got)
	}
	if got := rawCellValue(t, file, exportOrdersSheet, "I2"); got != "3" {
		t.Fatalf("portion count = %q, want 3", got)
	}

	if got := cellValue(t, file, exportOrderItemsSheet, "C2"); got != "Борщ" {
		t.Fatalf("dish name = %q, want Борщ", got)
	}
	if got := cellValue(t, file, exportOrderItemsSheet, "D2"); got != "Наваристый борщ" {
		t.Fatalf("description = %q, want Наваристый борщ", got)
	}
	if got := rawCellValue(t, file, exportOrderItemsSheet, "E2"); got != "250" {
		t.Fatalf("weight = %q, want 250", got)
	}
	if got := rawCellValue(t, file, exportOrderItemsSheet, "F2"); got != "2" {
		t.Fatalf("quantity = %q, want 2", got)
	}
	if got := rawCellValue(t, file, exportOrderItemsSheet, "G2"); got != "300" {
		t.Fatalf("unit price = %q, want 300", got)
	}
	if got := rawCellValue(t, file, exportOrderItemsSheet, "H2"); got != "600" {
		t.Fatalf("line total = %q, want 600", got)
	}
	if got := cellValue(t, file, exportOrderItemsSheet, "I2"); got != "RUB" {
		t.Fatalf("item currency = %q, want RUB", got)
	}

	if got := cellValue(t, file, exportIngredientsSheet, "D2"); got != "Свёкла" {
		t.Fatalf("ingredient = %q, want Свёкла", got)
	}
	if got := rawCellValue(t, file, exportIngredientsSheet, "E2"); got != "200" {
		t.Fatalf("ingredient quantity = %q, want 200", got)
	}
	if got := cellValue(t, file, exportIngredientsSheet, "F2"); got != "g" {
		t.Fatalf("ingredient unit = %q, want g", got)
	}

	if got := sheetRowCount(t, file, exportOrdersSheet); got != 3 {
		t.Fatalf("orders sheet rows = %d, want 3 (header + 2 orders)", got)
	}
	if got := sheetRowCount(t, file, exportOrderItemsSheet); got != 4 {
		t.Fatalf("items sheet rows = %d, want 4 (header + 3 items)", got)
	}
	if got := sheetRowCount(t, file, exportIngredientsSheet); got != 5 {
		t.Fatalf("ingredients sheet rows = %d, want 5 (header + 4 ingredients)", got)
	}

	if got := rawCellValue(t, file, exportOrdersSheet, "B2"); got == "" {
		t.Fatal("order date is empty")
	} else if _, err := strconv.ParseFloat(got, 64); err != nil {
		t.Fatalf("order date is not an Excel serial number: %q", got)
	}

	rows, err := file.GetRows(exportOrdersSheet)
	if err != nil {
		t.Fatalf("read orders sheet: %v", err)
	}
	forbiddenIDs := map[string]bool{
		strconv.FormatInt(beforeOrderID, 10): true,
		strconv.FormatInt(afterOrderID, 10):  true,
	}
	for _, row := range rows[1:] {
		if len(row) == 0 {
			continue
		}
		if forbiddenIDs[row[0]] {
			t.Fatalf("out-of-period order leaked into export: %s", row[0])
		}
	}
}

func TestExportOrdersWorkbookKeepsHistoricalPricesAndCurrency(t *testing.T) {
	service := newTestService(t)

	orderID := seedExportOrder(t, service.DB, "2026-11-10 10:00:00", true, "USD", 600, "Histórico")
	itemID := seedExportItem(t, service.DB, orderID, "Paella", "Arroz", 400, 2, 300, 600)
	seedExportIngredient(t, service.DB, itemID, "Arroz", "g", 800)

	if _, err := service.DB.Exec(`UPDATE site_settings SET currency = 'ARS' WHERE id = 1`); err != nil {
		t.Fatalf("change current currency: %v", err)
	}

	file, _ := buildExport(t, service, "2026-11-01", "2026-11-30")

	if got := cellValue(t, file, exportOrdersSheet, "F2"); got != "USD" {
		t.Fatalf("order currency = %q, want historical USD", got)
	}
	if got := rawCellValue(t, file, exportOrdersSheet, "G2"); got != "600" {
		t.Fatalf("order total = %q, want historical 600", got)
	}
	if got := cellValue(t, file, exportOrderItemsSheet, "C2"); got != "Paella" {
		t.Fatalf("item snapshot = %q, want Paella", got)
	}
	if got := rawCellValue(t, file, exportOrderItemsSheet, "G2"); got != "300" {
		t.Fatalf("unit price = %q, want snapshot 300", got)
	}
	if got := cellValue(t, file, exportOrderItemsSheet, "I2"); got != "USD" {
		t.Fatalf("item currency = %q, want USD", got)
	}

	summary := summaryValues(t, file)
	if got := summary["Сумма заказов, USD"]; got != "600" {
		t.Fatalf("USD summary = %q, want 600", got)
	}
	if _, exists := summary["Сумма заказов, ARS"]; exists {
		t.Fatal("summary used the current site currency instead of the frozen order currency")
	}
}

func TestExportOrdersWorkbookLeavesPricesEmptyWhenHidden(t *testing.T) {
	service := newTestService(t)

	orderID := seedExportOrder(t, service.DB, "2026-11-12 10:00:00", false, "RUB", nil, "Без цен")
	itemID := seedExportItem(t, service.DB, orderID, "Суп", "", 300, 1, 500, 500)
	seedExportIngredient(t, service.DB, itemID, "Вода", "ml", 300)

	file, _ := buildExport(t, service, "2026-11-01", "2026-11-30")

	if got := rawCellValue(t, file, exportOrdersSheet, "G2"); got != "" {
		t.Fatalf("hidden order total = %q, want empty", got)
	}
	if got := rawCellValue(t, file, exportOrderItemsSheet, "G2"); got != "" {
		t.Fatalf("hidden unit price = %q, want empty", got)
	}
	if got := rawCellValue(t, file, exportOrderItemsSheet, "H2"); got != "" {
		t.Fatalf("hidden line total = %q, want empty", got)
	}

	summary := summaryValues(t, file)
	if got := summary["Заказов без известной суммы"]; got != "1" {
		t.Fatalf("orders without known total = %q, want 1", got)
	}
	if _, exists := summary["Сумма заказов, RUB"]; exists {
		t.Fatal("hidden-price order was included in financial summary")
	}
}

func TestExportOrdersWorkbookLeavesUnknownPriceEmpty(t *testing.T) {
	service := newTestService(t)

	orderID := seedExportOrder(t, service.DB, "2026-11-13 10:00:00", true, "RUB", nil, "Смешанный")
	knownItemID := seedExportItem(t, service.DB, orderID, "Борщ", "", 250, 1, 300, 300)
	seedExportIngredient(t, service.DB, knownItemID, "Свёкла", "g", 100)
	unknownItemID := seedExportItem(t, service.DB, orderID, "Салат", "", 150, 2, nil, nil)
	seedExportIngredient(t, service.DB, unknownItemID, "Листья", "g", 100)

	file, _ := buildExport(t, service, "2026-11-01", "2026-11-30")

	if got := rawCellValue(t, file, exportOrdersSheet, "G2"); got != "" {
		t.Fatalf("mixed order total = %q, want empty", got)
	}
	if got := rawCellValue(t, file, exportOrderItemsSheet, "G2"); got != "300" {
		t.Fatalf("known unit price = %q, want 300", got)
	}
	if got := rawCellValue(t, file, exportOrderItemsSheet, "H2"); got != "300" {
		t.Fatalf("known line total = %q, want 300", got)
	}
	if got := rawCellValue(t, file, exportOrderItemsSheet, "G3"); got != "" {
		t.Fatalf("unknown unit price = %q, want empty", got)
	}
	if got := rawCellValue(t, file, exportOrderItemsSheet, "H3"); got != "" {
		t.Fatalf("unknown line total = %q, want empty", got)
	}

	summary := summaryValues(t, file)
	if got := summary["Заказов без известной суммы"]; got != "1" {
		t.Fatalf("orders without known total = %q, want 1", got)
	}
	if _, exists := summary["Сумма заказов, RUB"]; exists {
		t.Fatal("partially priced order was included in financial summary")
	}
}

func TestExportOrdersWorkbookSummarySeparatesCurrencies(t *testing.T) {
	service := newTestService(t)

	rubOrderID := seedExportOrder(t, service.DB, "2026-11-01 10:00:00", true, "RUB", 500, "RUB order")
	rubItemID := seedExportItem(t, service.DB, rubOrderID, "Борщ", "", 250, 1, 500, 500)
	seedExportIngredient(t, service.DB, rubItemID, "Свёкла", "g", 100)

	usdOrderID := seedExportOrder(t, service.DB, "2026-11-02 10:00:00", true, "USD", 300, "USD order")
	usdItemID := seedExportItem(t, service.DB, usdOrderID, "Soup", "", 250, 1, 300, 300)
	seedExportIngredient(t, service.DB, usdItemID, "Beet", "g", 100)

	secondUSDOrderID := seedExportOrder(t, service.DB, "2026-11-03 10:00:00", true, "USD", 200, "USD order 2")
	secondUSDItemID := seedExportItem(t, service.DB, secondUSDOrderID, "Bread", "", 50, 2, 100, 200)
	seedExportIngredient(t, service.DB, secondUSDItemID, "Flour", "g", 100)

	unknownOrderID := seedExportOrder(t, service.DB, "2026-11-04 10:00:00", false, "ARS", nil, "Unknown")
	unknownItemID := seedExportItem(t, service.DB, unknownOrderID, "Unknown", "", 100, 1, nil, nil)
	seedExportIngredient(t, service.DB, unknownItemID, "Unknown", "g", 100)

	file, _ := buildExport(t, service, "2026-11-01", "2026-11-30")
	summary := summaryValues(t, file)

	if got := summary["Сумма заказов, RUB"]; got != "500" {
		t.Fatalf("RUB summary = %q, want 500", got)
	}
	if got := summary["Сумма заказов, USD"]; got != "500" {
		t.Fatalf("USD summary = %q, want 500", got)
	}
	if _, exists := summary["Сумма заказов, ARS"]; exists {
		t.Fatal("unknown ARS total was included in financial summary")
	}
	if got := summary["Общее количество заказов"]; got != "4" {
		t.Fatalf("order count = %q, want 4", got)
	}
	if got := summary["Общее количество позиций"]; got != "4" {
		t.Fatalf("item count = %q, want 4", got)
	}
	if got := summary["Общее количество порций"]; got != "5" {
		t.Fatalf("portion count = %q, want 5", got)
	}
	if got := summary["Заказов без известной суммы"]; got != "1" {
		t.Fatalf("orders without known total = %q, want 1", got)
	}
}

func TestExportOrdersWorkbookHasTablesAndFrozenHeaders(t *testing.T) {
	service := newTestService(t)

	orderID := seedExportOrder(t, service.DB, "2026-11-10 10:00:00", true, "RUB", 300, "Иван")
	itemID := seedExportItem(t, service.DB, orderID, "Борщ", "", 250, 1, 300, 300)
	seedExportIngredient(t, service.DB, itemID, "Свёкла", "g", 100)

	file, _ := buildExport(t, service, "2026-11-01", "2026-11-30")

	for _, sheet := range []string{
		exportOrdersSheet,
		exportOrderItemsSheet,
		exportIngredientsSheet,
		exportSummarySheet,
	} {
		tables, err := file.GetTables(sheet)
		if err != nil {
			t.Fatalf("get tables of %s: %v", sheet, err)
		}
		if len(tables) != 1 {
			t.Fatalf("%s table count = %d, want 1", sheet, len(tables))
		}

		panes, err := file.GetPanes(sheet)
		if err != nil {
			t.Fatalf("get panes of %s: %v", sheet, err)
		}
		if !panes.Freeze || panes.YSplit != 1 {
			t.Fatalf("%s header is not frozen: %#v", sheet, panes)
		}
	}
}

func TestExportOrdersWorkbookEmptyPeriod(t *testing.T) {
	service := newTestService(t)

	seedExportOrder(t, service.DB, "2026-10-31 10:00:00", true, "RUB", 100, "Outside")

	file, _ := buildExport(t, service, "2026-11-01", "2026-11-30")

	sheets := file.GetSheetList()
	wantSheets := []string{
		exportOrdersSheet,
		exportOrderItemsSheet,
		exportIngredientsSheet,
		exportSummarySheet,
	}
	if len(sheets) != len(wantSheets) {
		t.Fatalf("sheets = %#v, want %#v", sheets, wantSheets)
	}
	for index, name := range wantSheets {
		if sheets[index] != name {
			t.Fatalf("sheet %d = %q, want %q", index, sheets[index], name)
		}
	}

	if got := sheetRowCount(t, file, exportOrdersSheet); got != 1 {
		t.Fatalf("empty orders sheet rows = %d, want only header", got)
	}
	if got := sheetRowCount(t, file, exportOrderItemsSheet); got != 1 {
		t.Fatalf("empty items sheet rows = %d, want only header", got)
	}
	if got := sheetRowCount(t, file, exportIngredientsSheet); got != 1 {
		t.Fatalf("empty ingredients sheet rows = %d, want only header", got)
	}

	summary := summaryValues(t, file)
	if got := summary["Общее количество заказов"]; got != "0" {
		t.Fatalf("empty order count = %q, want 0", got)
	}
	if got := summary["Общее количество позиций"]; got != "0" {
		t.Fatalf("empty item count = %q, want 0", got)
	}
	if _, exists := summary["Сумма заказов, RUB"]; exists {
		t.Fatal("empty export has a currency summary row")
	}
}

func TestExportOrdersWorkbookWritesUserTextAsText(t *testing.T) {
	service := newTestService(t)

	orderID := seedExportOrder(
		t, service.DB, "2026-11-15 10:00:00", true, "RUB", 100, "=HYPERLINK(\"https://evil\")",
	)
	itemID := seedExportItem(
		t, service.DB, orderID, "=1+1", "+cmd|' /C calc'!A0", 100, 1, 100, 100,
	)
	seedExportIngredient(t, service.DB, itemID, "=SUM(A1:A2)", "g", 100)

	file, _ := buildExport(t, service, "2026-11-01", "2026-11-30")

	formulaCells := []struct {
		sheet string
		cell  string
	}{
		{exportOrdersSheet, "C2"},
		{exportOrderItemsSheet, "C2"},
		{exportOrderItemsSheet, "D2"},
		{exportIngredientsSheet, "D2"},
	}
	for _, item := range formulaCells {
		formula, err := file.GetCellFormula(item.sheet, item.cell)
		if err != nil {
			t.Fatalf("get formula %s!%s: %v", item.sheet, item.cell, err)
		}
		if formula != "" {
			t.Fatalf("%s!%s became a formula: %q", item.sheet, item.cell, formula)
		}
	}

	if got := cellValue(t, file, exportOrdersSheet, "C2"); got != "=HYPERLINK(\"https://evil\")" {
		t.Fatalf("customer text = %q, want literal text", got)
	}
}

func TestExportOrdersWorkbookDoesNotChangeStoredOrders(t *testing.T) {
	service := newTestService(t)

	orderID := seedExportOrder(t, service.DB, "2026-11-10 10:00:00", true, "RUB", 300, "Иван")
	itemID := seedExportItem(t, service.DB, orderID, "Борщ", "", 250, 1, 300, 300)
	seedExportIngredient(t, service.DB, itemID, "Свёкла", "g", 100)

	beforeOrders := countRows(t, service, `SELECT COUNT(*) FROM orders`)
	beforeItems := countRows(t, service, `SELECT COUNT(*) FROM order_items`)
	beforeIngredients := countRows(t, service, `SELECT COUNT(*) FROM order_ingredients`)

	buildExport(t, service, "2026-11-01", "2026-11-30")

	if got := countRows(t, service, `SELECT COUNT(*) FROM orders`); got != beforeOrders {
		t.Fatalf("orders count changed: %d -> %d", beforeOrders, got)
	}
	if got := countRows(t, service, `SELECT COUNT(*) FROM order_items`); got != beforeItems {
		t.Fatalf("order items count changed: %d -> %d", beforeItems, got)
	}
	if got := countRows(t, service, `SELECT COUNT(*) FROM order_ingredients`); got != beforeIngredients {
		t.Fatalf("order ingredients count changed: %d -> %d", beforeIngredients, got)
	}

	order, err := service.GetAdminOrder(orderID)
	if err != nil {
		t.Fatalf("get order after export: %v", err)
	}
	if order.Total == nil || *order.Total != 300 {
		t.Fatalf("order total after export = %v, want 300", order.Total)
	}
}

func TestExportOrdersHandlerValidatesPeriod(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	cases := []struct {
		name string
		url  string
		want int
	}{
		{name: "missing dates", url: "/api/admin/orders/export", want: http.StatusBadRequest},
		{name: "missing end", url: "/api/admin/orders/export?start_date=2026-11-01", want: http.StatusBadRequest},
		{name: "invalid start", url: "/api/admin/orders/export?start_date=2026-13-01&end_date=2026-11-30", want: http.StatusBadRequest},
		{name: "reversed", url: "/api/admin/orders/export?start_date=2026-12-01&end_date=2026-11-30", want: http.StatusBadRequest},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, testCase.url, nil)

			handler.ExportOrders(recorder, request)

			if recorder.Code != testCase.want {
				t.Fatalf("status = %d, want %d", recorder.Code, testCase.want)
			}
		})
	}
}

func TestExportOrdersHandlerReturnsWorkbook(t *testing.T) {
	service := newTestService(t)
	handler := &Handler{Service: service}

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodGet,
		"/api/admin/orders/export?start_date=2026-11-01&end_date=2026-11-30",
		nil,
	)

	handler.ExportOrders(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" {
		t.Fatalf("content type = %q", got)
	}
	if got := recorder.Header().Get("Content-Disposition"); got != `attachment; filename="orders_2026-11-01_2026-11-30.xlsx"` {
		t.Fatalf("content disposition = %q", got)
	}

	file, err := excelize.OpenReader(bytes.NewReader(recorder.Body.Bytes()))
	if err != nil {
		t.Fatalf("open handler workbook: %v", err)
	}
	defer file.Close()

	if got := len(file.GetSheetList()); got != 4 {
		t.Fatalf("sheet count = %d, want 4", got)
	}
}

func TestExportKeepsNormalizedPhoneAsText(t *testing.T) {
	service := newTestService(t)

	orderID := seedExportOrder(
		t, service.DB, "2026-11-06 10:00:00", true, "ARS", 500, "Cliente",
	)
	if _, err := service.DB.Exec(
		`UPDATE orders SET customer_phone = ? WHERE id = ?`,
		"+5491112345678",
		orderID,
	); err != nil {
		t.Fatalf("set normalized phone: %v", err)
	}
	seedExportItem(t, service.DB, orderID, "Milanesa", "", 200, 1, 500, 500)

	file, _ := buildExport(t, service, "2026-11-01", "2026-11-30")

	if got := cellValue(t, file, exportOrdersSheet, "D2"); got != "+5491112345678" {
		t.Fatalf("exported phone = %q, want +5491112345678", got)
	}
}
