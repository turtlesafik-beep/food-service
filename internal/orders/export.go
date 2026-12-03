package orders

import (
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/xuri/excelize/v2"
)

const (
	exportOrdersSheet      = "Заказы"
	exportOrderItemsSheet  = "Позиции заказов"
	exportIngredientsSheet = "Ингредиенты"
	exportSummarySheet     = "Сводка"

	exportDateLayout      = "2006-01-02"
	exportTimestampLayout = "2006-01-02 15:04:05"
	exportTimeZone        = "America/Argentina/Buenos_Aires"
)

// ExportOrder is one row of the "Заказы" sheet. Total is nil when the order
// has no trustworthy historical total (prices were hidden or a price was
// unknown). It must never be rendered as zero.
type ExportOrder struct {
	OrderID       int64
	CreatedAt     time.Time
	CustomerName  string
	CustomerPhone string
	Comment       string
	Currency      string
	Total         *int64
	ItemCount     int
	PortionCount  float64
}

// ExportItem is one row of the "Позиции заказов" sheet. Prices are taken only
// from the order_items snapshot and remain nil for orders created with hidden
// prices or with unknown prices.
type ExportItem struct {
	OrderID     int64
	CreatedAt   time.Time
	DishName    string
	Description string
	WeightGrams *int64
	Quantity    float64
	UnitPrice   *int64
	LineTotal   *int64
	Currency    string
}

// ExportIngredient is one row of the "Ингредиенты" sheet. Quantity is the
// value stored in order_ingredients, which already includes the ordered
// portion count.
type ExportIngredient struct {
	OrderID   int64
	CreatedAt time.Time
	DishName  string
	Name      string
	Quantity  float64
	Unit      string
}

// ExportReport contains the immutable historical data selected for a period.
type ExportReport struct {
	Start       time.Time
	End         time.Time
	Orders      []ExportOrder
	Items       []ExportItem
	Ingredients []ExportIngredient
}

// ExportFileName returns the human-readable download name for a period.
func ExportFileName(start, end time.Time) string {
	return fmt.Sprintf(
		"orders_%s_%s.xlsx",
		start.Format(exportDateLayout),
		end.Format(exportDateLayout),
	)
}

// ExportOrdersExcel builds a complete .xlsx workbook for all orders whose
// creation date falls inside the inclusive period. It only reads snapshots
// and never writes to the database.
func (s *Service) ExportOrdersExcel(start, end time.Time) ([]byte, error) {
	if start.IsZero() || end.IsZero() {
		return nil, errors.New("export period is required")
	}
	if start.After(end) {
		return nil, errors.New("export period start must not be after its end")
	}

	report, err := s.loadExportReport(start, end)
	if err != nil {
		return nil, err
	}

	return report.buildWorkbook()
}

// exportPeriodBounds converts the inclusive Argentina calendar-date period into
// the half-open UTC interval used to compare against SQLite's UTC timestamps.
func exportPeriodBounds(start, end time.Time) (string, string, error) {
	location, err := time.LoadLocation(exportTimeZone)
	if err != nil {
		return "", "", fmt.Errorf("load export time zone %q: %w", exportTimeZone, err)
	}

	startUTC := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, location).UTC()
	endUTC := time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, location).
		AddDate(0, 0, 1).
		UTC()

	return startUTC.Format(exportTimestampLayout), endUTC.Format(exportTimestampLayout), nil
}

type exportOrderMeta struct {
	showPrices    bool
	currency      string
	storedTotal   sql.NullInt64
	itemCount     int
	portionCount  float64
	knownTotal    int64
	totalComplete bool
	hasItems      bool
}

func (s *Service) loadExportReport(start, end time.Time) (*ExportReport, error) {
	startBound, endBound, err := exportPeriodBounds(start, end)
	if err != nil {
		return nil, err
	}

	rows, err := s.DB.Query(`
		SELECT id, created_at, customer_name, customer_phone, comment,
		       show_prices, currency, total
		FROM orders
		WHERE created_at >= ? AND created_at < ?
		ORDER BY created_at, id
	`, startBound, endBound)
	if err != nil {
		return nil, fmt.Errorf("get orders for export: %w", err)
	}
	defer rows.Close()

	report := &ExportReport{
		Start:  start,
		End:    end,
		Orders: make([]ExportOrder, 0),
	}
	metas := make([]exportOrderMeta, 0)
	orderIndexes := make(map[int64]int)

	for rows.Next() {
		var (
			order       ExportOrder
			createdAt   string
			showPrices  int
			storedTotal sql.NullInt64
		)

		if err := rows.Scan(
			&order.OrderID,
			&createdAt,
			&order.CustomerName,
			&order.CustomerPhone,
			&order.Comment,
			&showPrices,
			&order.Currency,
			&storedTotal,
		); err != nil {
			return nil, fmt.Errorf("read order for export: %w", err)
		}

		order.CreatedAt = parseExportTime(createdAt)
		report.Orders = append(report.Orders, order)
		metas = append(metas, exportOrderMeta{
			showPrices:    showPrices != 0,
			currency:      order.Currency,
			storedTotal:   storedTotal,
			totalComplete: true,
		})
		orderIndexes[order.OrderID] = len(report.Orders) - 1
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate orders for export: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close orders for export: %w", err)
	}

	if err := s.loadExportItems(report, metas, orderIndexes, startBound, endBound); err != nil {
		return nil, err
	}
	if err := s.loadExportIngredients(report, startBound, endBound); err != nil {
		return nil, err
	}

	for i := range report.Orders {
		meta := &metas[i]
		report.Orders[i].ItemCount = meta.itemCount
		report.Orders[i].PortionCount = meta.portionCount

		if !meta.showPrices {
			continue
		}

		if meta.storedTotal.Valid {
			value := meta.storedTotal.Int64
			report.Orders[i].Total = &value
			continue
		}

		// Older snapshots may not have orders.total. A total computed from
		// frozen line totals is still trustworthy only when every position has
		// a known historical amount.
		if meta.hasItems && meta.totalComplete {
			value := meta.knownTotal
			report.Orders[i].Total = &value
		}
	}

	return report, nil
}

func (s *Service) loadExportItems(
	report *ExportReport,
	metas []exportOrderMeta,
	orderIndexes map[int64]int,
	startBound, endBound string,
) error {
	rows, err := s.DB.Query(`
		SELECT oi.order_id, o.created_at, oi.dish_name, oi.description,
		       oi.weight_grams, oi.quantity, oi.unit_price, oi.line_total
		FROM order_items oi
		JOIN orders o ON o.id = oi.order_id
		WHERE o.created_at >= ? AND o.created_at < ?
		ORDER BY oi.order_id, oi.id
	`, startBound, endBound)
	if err != nil {
		return fmt.Errorf("get order items for export: %w", err)
	}
	defer rows.Close()

	report.Items = make([]ExportItem, 0)

	for rows.Next() {
		var (
			item        ExportItem
			createdAt   string
			weightGrams sql.NullInt64
			unitPrice   sql.NullInt64
			lineTotal   sql.NullInt64
		)

		if err := rows.Scan(
			&item.OrderID,
			&createdAt,
			&item.DishName,
			&item.Description,
			&weightGrams,
			&item.Quantity,
			&unitPrice,
			&lineTotal,
		); err != nil {
			return fmt.Errorf("read order item for export: %w", err)
		}

		index, ok := orderIndexes[item.OrderID]
		if !ok {
			continue
		}
		meta := &metas[index]

		item.CreatedAt = parseExportTime(createdAt)
		item.Currency = meta.currency

		if weightGrams.Valid {
			weight := weightGrams.Int64
			item.WeightGrams = &weight
		}

		if meta.showPrices {
			if unitPrice.Valid {
				price := unitPrice.Int64
				item.UnitPrice = &price
			}
			if lineTotal.Valid {
				total := lineTotal.Int64
				item.LineTotal = &total
			} else if unitPrice.Valid {
				total := int64(float64(unitPrice.Int64) * item.Quantity)
				item.LineTotal = &total
			}
		}

		meta.itemCount++
		meta.portionCount += item.Quantity
		meta.hasItems = true

		if meta.showPrices && item.LineTotal != nil {
			meta.knownTotal += *item.LineTotal
		} else {
			meta.totalComplete = false
		}

		report.Items = append(report.Items, item)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate order items for export: %w", err)
	}

	return nil
}

func (s *Service) loadExportIngredients(report *ExportReport, startBound, endBound string) error {
	rows, err := s.DB.Query(`
		SELECT oi.order_id, o.created_at, oi.dish_name,
		       oig.ingredient_name, oig.unit, oig.quantity
		FROM order_ingredients oig
		JOIN order_items oi ON oi.id = oig.order_item_id
		JOIN orders o ON o.id = oi.order_id
		WHERE o.created_at >= ? AND o.created_at < ?
		ORDER BY oi.order_id, oi.id, oig.id
	`, startBound, endBound)
	if err != nil {
		return fmt.Errorf("get order ingredients for export: %w", err)
	}
	defer rows.Close()

	report.Ingredients = make([]ExportIngredient, 0)

	for rows.Next() {
		var (
			ingredient ExportIngredient
			createdAt  string
		)

		if err := rows.Scan(
			&ingredient.OrderID,
			&createdAt,
			&ingredient.DishName,
			&ingredient.Name,
			&ingredient.Unit,
			&ingredient.Quantity,
		); err != nil {
			return fmt.Errorf("read order ingredient for export: %w", err)
		}

		ingredient.CreatedAt = parseExportTime(createdAt)
		report.Ingredients = append(report.Ingredients, ingredient)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate order ingredients for export: %w", err)
	}

	return nil
}

func parseExportTime(value string) time.Time {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}
	}

	layouts := []string{
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05.999999999",
		time.RFC3339Nano,
		time.RFC3339,
		exportDateLayout,
	}

	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed
		}
	}

	return time.Time{}
}

const (
	exportHeaderFill      = "FF1D4B3B"
	exportHeaderFontColor = "FFE9FFF5"
)

type exportStyles struct {
	header   int
	dateTime int
	date     int
	money    int
	quantity int
	weight   int
}

func (report *ExportReport) buildWorkbook() ([]byte, error) {
	file := excelize.NewFile()
	defer file.Close()

	firstSheet := file.GetSheetName(0)
	if err := file.SetSheetName(firstSheet, exportOrdersSheet); err != nil {
		return nil, fmt.Errorf("rename orders sheet: %w", err)
	}

	for _, sheet := range []string{
		exportOrderItemsSheet,
		exportIngredientsSheet,
		exportSummarySheet,
	} {
		if _, err := file.NewSheet(sheet); err != nil {
			return nil, fmt.Errorf("create sheet %q: %w", sheet, err)
		}
	}

	styles, err := buildExportStyles(file)
	if err != nil {
		return nil, err
	}

	if err := report.writeOrdersSheet(file, styles); err != nil {
		return nil, err
	}
	if err := report.writeItemsSheet(file, styles); err != nil {
		return nil, err
	}
	if err := report.writeIngredientsSheet(file, styles); err != nil {
		return nil, err
	}
	if err := report.writeSummarySheet(file, styles); err != nil {
		return nil, err
	}

	file.SetActiveSheet(0)

	buffer, err := file.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("write orders workbook: %w", err)
	}

	return buffer.Bytes(), nil
}

func buildExportStyles(file *excelize.File) (exportStyles, error) {
	header, err := file.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:  true,
			Color: exportHeaderFontColor,
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Pattern: 1,
			Color:   []string{exportHeaderFill},
		},
		Alignment: &excelize.Alignment{
			Vertical:   "center",
			WrapText:   true,
			Horizontal: "left",
		},
	})
	if err != nil {
		return exportStyles{}, fmt.Errorf("create header style: %w", err)
	}

	dateTime, err := file.NewStyle(&excelize.Style{
		CustomNumFmt: stringPointer("dd.mm.yyyy hh:mm"),
	})
	if err != nil {
		return exportStyles{}, fmt.Errorf("create datetime style: %w", err)
	}

	date, err := file.NewStyle(&excelize.Style{
		CustomNumFmt: stringPointer("dd.mm.yyyy"),
	})
	if err != nil {
		return exportStyles{}, fmt.Errorf("create date style: %w", err)
	}

	money, err := file.NewStyle(&excelize.Style{
		CustomNumFmt: stringPointer("#,##0"),
	})
	if err != nil {
		return exportStyles{}, fmt.Errorf("create money style: %w", err)
	}

	quantity, err := file.NewStyle(&excelize.Style{
		CustomNumFmt: stringPointer("#,##0.###"),
	})
	if err != nil {
		return exportStyles{}, fmt.Errorf("create quantity style: %w", err)
	}

	weight, err := file.NewStyle(&excelize.Style{
		CustomNumFmt: stringPointer(`#,##0" г"`),
	})
	if err != nil {
		return exportStyles{}, fmt.Errorf("create weight style: %w", err)
	}

	return exportStyles{
		header:   header,
		dateTime: dateTime,
		date:     date,
		money:    money,
		quantity: quantity,
		weight:   weight,
	}, nil
}

func (report *ExportReport) writeOrdersSheet(file *excelize.File, styles exportStyles) error {
	headers := []string{
		"Номер заказа",
		"Дата и время",
		"Имя клиента",
		"Телефон",
		"Комментарий",
		"Валюта",
		"Общая сумма",
		"Количество позиций",
		"Общее количество порций",
	}

	if err := prepareExportSheet(file, exportOrdersSheet, headers, styles.header); err != nil {
		return err
	}

	for index, order := range report.Orders {
		row := index + 2

		if err := setExportInt(file, exportOrdersSheet, row, 1, order.OrderID); err != nil {
			return err
		}
		if !order.CreatedAt.IsZero() {
			if err := file.SetCellValue(exportOrdersSheet, exportCell(2, row), order.CreatedAt); err != nil {
				return err
			}
			if err := file.SetCellStyle(exportOrdersSheet, exportCell(2, row), exportCell(2, row), styles.dateTime); err != nil {
				return err
			}
		}
		for column, value := range []string{
			order.CustomerName,
			order.CustomerPhone,
			order.Comment,
			order.Currency,
		} {
			if err := setExportText(file, exportOrdersSheet, row, column+3, value); err != nil {
				return err
			}
		}
		if order.Total != nil {
			if err := setExportIntWithStyle(file, exportOrdersSheet, row, 7, *order.Total, styles.money); err != nil {
				return err
			}
		}
		if err := setExportInt(file, exportOrdersSheet, row, 8, int64(order.ItemCount)); err != nil {
			return err
		}
		if err := setExportFloat(file, exportOrdersSheet, row, 9, order.PortionCount); err != nil {
			return err
		}
	}

	if err := finishExportSheet(
		file,
		exportOrdersSheet,
		len(headers),
		len(report.Orders),
		"OrdersTable",
		[]exportColumnWidth{
			{column: "A", width: 14},
			{column: "B", width: 20},
			{column: "C", width: 24},
			{column: "D", width: 20},
			{column: "E", width: 34},
			{column: "F", width: 10},
			{column: "G", width: 16},
			{column: "H", width: 18},
			{column: "I", width: 22},
		},
	); err != nil {
		return err
	}

	if len(report.Orders) > 0 {
		if err := file.SetCellStyle(
			exportOrdersSheet,
			exportCell(8, 2),
			exportCell(8, len(report.Orders)+1),
			styles.quantity,
		); err != nil {
			return err
		}
		if err := file.SetCellStyle(
			exportOrdersSheet,
			exportCell(9, 2),
			exportCell(9, len(report.Orders)+1),
			styles.quantity,
		); err != nil {
			return err
		}
	}

	return nil
}

func (report *ExportReport) writeItemsSheet(file *excelize.File, styles exportStyles) error {
	headers := []string{
		"Номер заказа",
		"Дата заказа",
		"Название блюда",
		"Описание",
		"Вес",
		"Количество порций",
		"Цена за единицу",
		"Сумма позиции",
		"Валюта",
	}

	if err := prepareExportSheet(file, exportOrderItemsSheet, headers, styles.header); err != nil {
		return err
	}

	for index, item := range report.Items {
		row := index + 2

		if err := setExportInt(file, exportOrderItemsSheet, row, 1, item.OrderID); err != nil {
			return err
		}
		if !item.CreatedAt.IsZero() {
			if err := file.SetCellValue(exportOrderItemsSheet, exportCell(2, row), item.CreatedAt); err != nil {
				return err
			}
			if err := file.SetCellStyle(exportOrderItemsSheet, exportCell(2, row), exportCell(2, row), styles.dateTime); err != nil {
				return err
			}
		}
		if err := setExportText(file, exportOrderItemsSheet, row, 3, item.DishName); err != nil {
			return err
		}
		if err := setExportText(file, exportOrderItemsSheet, row, 4, item.Description); err != nil {
			return err
		}
		if item.WeightGrams != nil {
			if err := setExportIntWithStyle(file, exportOrderItemsSheet, row, 5, *item.WeightGrams, styles.weight); err != nil {
				return err
			}
		}
		if err := setExportFloat(file, exportOrderItemsSheet, row, 6, item.Quantity); err != nil {
			return err
		}
		if item.UnitPrice != nil {
			if err := setExportIntWithStyle(file, exportOrderItemsSheet, row, 7, *item.UnitPrice, styles.money); err != nil {
				return err
			}
		}
		if item.LineTotal != nil {
			if err := setExportIntWithStyle(file, exportOrderItemsSheet, row, 8, *item.LineTotal, styles.money); err != nil {
				return err
			}
		}
		if err := setExportText(file, exportOrderItemsSheet, row, 9, item.Currency); err != nil {
			return err
		}
	}

	if err := finishExportSheet(
		file,
		exportOrderItemsSheet,
		len(headers),
		len(report.Items),
		"OrderItemsTable",
		[]exportColumnWidth{
			{column: "A", width: 14},
			{column: "B", width: 20},
			{column: "C", width: 28},
			{column: "D", width: 40},
			{column: "E", width: 12},
			{column: "F", width: 20},
			{column: "G", width: 18},
			{column: "H", width: 18},
			{column: "I", width: 10},
		},
	); err != nil {
		return err
	}

	if len(report.Items) > 0 {
		if err := file.SetCellStyle(
			exportOrderItemsSheet,
			exportCell(6, 2),
			exportCell(6, len(report.Items)+1),
			styles.quantity,
		); err != nil {
			return err
		}
	}

	return nil
}

func (report *ExportReport) writeIngredientsSheet(file *excelize.File, styles exportStyles) error {
	headers := []string{
		"Номер заказа",
		"Дата заказа",
		"Название блюда",
		"Название ингредиента",
		"Количество",
		"Единица измерения",
	}

	if err := prepareExportSheet(file, exportIngredientsSheet, headers, styles.header); err != nil {
		return err
	}

	for index, ingredient := range report.Ingredients {
		row := index + 2

		if err := setExportInt(file, exportIngredientsSheet, row, 1, ingredient.OrderID); err != nil {
			return err
		}
		if !ingredient.CreatedAt.IsZero() {
			if err := file.SetCellValue(exportIngredientsSheet, exportCell(2, row), ingredient.CreatedAt); err != nil {
				return err
			}
			if err := file.SetCellStyle(exportIngredientsSheet, exportCell(2, row), exportCell(2, row), styles.dateTime); err != nil {
				return err
			}
		}
		if err := setExportText(file, exportIngredientsSheet, row, 3, ingredient.DishName); err != nil {
			return err
		}
		if err := setExportText(file, exportIngredientsSheet, row, 4, ingredient.Name); err != nil {
			return err
		}
		if err := setExportFloat(file, exportIngredientsSheet, row, 5, ingredient.Quantity); err != nil {
			return err
		}
		if err := setExportText(file, exportIngredientsSheet, row, 6, ingredient.Unit); err != nil {
			return err
		}
	}

	if err := finishExportSheet(
		file,
		exportIngredientsSheet,
		len(headers),
		len(report.Ingredients),
		"OrderIngredientsTable",
		[]exportColumnWidth{
			{column: "A", width: 14},
			{column: "B", width: 20},
			{column: "C", width: 30},
			{column: "D", width: 30},
			{column: "E", width: 14},
			{column: "F", width: 18},
		},
	); err != nil {
		return err
	}

	if len(report.Ingredients) > 0 {
		if err := file.SetCellStyle(
			exportIngredientsSheet,
			exportCell(5, 2),
			exportCell(5, len(report.Ingredients)+1),
			styles.quantity,
		); err != nil {
			return err
		}
	}

	return nil
}

func (report *ExportReport) writeSummarySheet(file *excelize.File, styles exportStyles) error {
	headers := []string{"Показатель", "Значение"}
	if err := prepareExportSheet(file, exportSummarySheet, headers, styles.header); err != nil {
		return err
	}

	currencyTotals := make(map[string]int64)
	withoutKnownTotal := 0
	for _, order := range report.Orders {
		if order.Total == nil {
			withoutKnownTotal++
			continue
		}
		currencyTotals[order.Currency] += *order.Total
	}

	row := 2
	if err := writeSummaryText(file, exportSummarySheet, row, "Дата начала периода"); err != nil {
		return err
	}
	if err := file.SetCellValue(exportSummarySheet, exportCell(2, row), report.Start); err != nil {
		return err
	}
	if err := file.SetCellStyle(exportSummarySheet, exportCell(2, row), exportCell(2, row), styles.date); err != nil {
		return err
	}
	row++

	if err := writeSummaryText(file, exportSummarySheet, row, "Дата окончания периода"); err != nil {
		return err
	}
	if err := file.SetCellValue(exportSummarySheet, exportCell(2, row), report.End); err != nil {
		return err
	}
	if err := file.SetCellStyle(exportSummarySheet, exportCell(2, row), exportCell(2, row), styles.date); err != nil {
		return err
	}
	row++

	summaryValues := []struct {
		label string
		value float64
	}{
		{label: "Общее количество заказов", value: float64(len(report.Orders))},
		{label: "Общее количество позиций", value: float64(len(report.Items))},
		{label: "Общее количество порций", value: summaryPortions(report.Orders)},
		{label: "Заказов без известной суммы", value: float64(withoutKnownTotal)},
	}

	for _, item := range summaryValues {
		if err := writeSummaryText(file, exportSummarySheet, row, item.label); err != nil {
			return err
		}
		if err := setExportFloat(file, exportSummarySheet, row, 2, item.value); err != nil {
			return err
		}
		if err := file.SetCellStyle(exportSummarySheet, exportCell(2, row), exportCell(2, row), styles.quantity); err != nil {
			return err
		}
		row++
	}

	currencies := make([]string, 0, len(currencyTotals))
	for currency := range currencyTotals {
		currencies = append(currencies, currency)
	}
	sort.Strings(currencies)

	for _, currency := range currencies {
		label := "Сумма заказов"
		if currency == "" {
			label += " (валюта не указана)"
		} else {
			label += ", " + currency
		}

		if err := writeSummaryText(file, exportSummarySheet, row, label); err != nil {
			return err
		}
		if err := setExportIntWithStyle(file, exportSummarySheet, row, 2, currencyTotals[currency], styles.money); err != nil {
			return err
		}
		row++
	}

	lastRow := row - 1
	if lastRow >= 2 {
		lastCell := exportCell(len(headers), lastRow)
		showHeader := true
		showRowStripes := true
		if err := file.AddTable(exportSummarySheet, &excelize.Table{
			Range:          "A1:" + lastCell,
			Name:           "SummaryTable",
			StyleName:      "TableStyleMedium2",
			ShowHeaderRow:  &showHeader,
			ShowRowStripes: &showRowStripes,
		}); err != nil {
			return fmt.Errorf("add summary table: %w", err)
		}
	}

	if err := file.SetColWidth(exportSummarySheet, "A", "A", 38); err != nil {
		return err
	}
	if err := file.SetColWidth(exportSummarySheet, "B", "B", 24); err != nil {
		return err
	}
	if err := file.SetRowHeight(exportSummarySheet, 1, 24); err != nil {
		return err
	}
	if err := freezeExportHeader(file, exportSummarySheet); err != nil {
		return err
	}

	return nil
}

func summaryPortions(orders []ExportOrder) float64 {
	var total float64
	for _, order := range orders {
		total += order.PortionCount
	}
	return total
}

type exportColumnWidth struct {
	column string
	width  float64
}

func prepareExportSheet(file *excelize.File, sheet string, headers []string, headerStyle int) error {
	for index, header := range headers {
		cell := exportCell(index+1, 1)
		if err := file.SetCellStr(sheet, cell, header); err != nil {
			return err
		}
		if err := file.SetCellStyle(sheet, cell, cell, headerStyle); err != nil {
			return err
		}
	}
	return nil
}

func finishExportSheet(
	file *excelize.File,
	sheet string,
	columns int,
	rows int,
	tableName string,
	widths []exportColumnWidth,
) error {
	if rows > 0 {
		lastCell := exportCell(columns, rows+1)
		showHeader := true
		showRowStripes := true
		if err := file.AddTable(sheet, &excelize.Table{
			Range:          "A1:" + lastCell,
			Name:           tableName,
			StyleName:      "TableStyleMedium2",
			ShowHeaderRow:  &showHeader,
			ShowRowStripes: &showRowStripes,
		}); err != nil {
			return fmt.Errorf("add %s table: %w", sheet, err)
		}
	} else {
		lastHeader := exportCell(columns, 1)
		if err := file.AutoFilter(sheet, "A1:"+lastHeader, []excelize.AutoFilterOptions{}); err != nil {
			return fmt.Errorf("set %s auto filter: %w", sheet, err)
		}
	}

	for _, width := range widths {
		if err := file.SetColWidth(sheet, width.column, width.column, width.width); err != nil {
			return fmt.Errorf("set %s column width: %w", sheet, err)
		}
	}
	if err := file.SetRowHeight(sheet, 1, 28); err != nil {
		return fmt.Errorf("set %s header height: %w", sheet, err)
	}
	if err := freezeExportHeader(file, sheet); err != nil {
		return err
	}

	return nil
}

func freezeExportHeader(file *excelize.File, sheet string) error {
	if err := file.SetPanes(sheet, &excelize.Panes{
		Freeze:      true,
		YSplit:      1,
		TopLeftCell: "A2",
		ActivePane:  "bottomLeft",
	}); err != nil {
		return fmt.Errorf("freeze %s header: %w", sheet, err)
	}
	return nil
}

func writeSummaryText(file *excelize.File, sheet string, row int, value string) error {
	return file.SetCellStr(sheet, exportCell(1, row), value)
}

func setExportText(file *excelize.File, sheet string, row, column int, value string) error {
	if value == "" {
		return nil
	}
	// SetCellStr writes a shared string, so user-provided text such as
	// "=HYPERLINK(...)" can never become an executable Excel formula.
	return file.SetCellStr(sheet, exportCell(column, row), value)
}

func setExportInt(file *excelize.File, sheet string, row, column int, value int64) error {
	return file.SetCellInt(sheet, exportCell(column, row), value)
}

func setExportIntWithStyle(
	file *excelize.File,
	sheet string,
	row, column int,
	value int64,
	style int,
) error {
	cell := exportCell(column, row)
	if err := file.SetCellInt(sheet, cell, value); err != nil {
		return err
	}
	return file.SetCellStyle(sheet, cell, cell, style)
}

func setExportFloat(file *excelize.File, sheet string, row, column int, value float64) error {
	return file.SetCellFloat(sheet, exportCell(column, row), value, -1, 64)
}

func exportCell(column, row int) string {
	cell, err := excelize.CoordinatesToCellName(column, row)
	if err != nil {
		return "A1"
	}
	return cell
}

func stringPointer(value string) *string {
	return &value
}
