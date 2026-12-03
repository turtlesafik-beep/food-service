package orders

import (
	"strconv"
	"testing"
	"time"
)

func TestExportOrdersUsesArgentinaCalendarDates(t *testing.T) {
	testCases := []struct {
		name      string
		createdAt string
		start     string
		end       string
		included  bool
	}{
		{
			name:      "late evening Argentina time belongs to the same calendar day",
			createdAt: "2026-12-02 02:30:00", // 2026-12-01 23:30 America/Argentina/Buenos_Aires
			start:     "2026-12-01",
			end:       "2026-12-01",
			included:  true,
		},
		{
			name:      "after midnight Argentina time belongs to the next calendar day",
			createdAt: "2026-12-02 03:30:00", // 2026-12-02 00:30 America/Argentina/Buenos_Aires
			start:     "2026-12-01",
			end:       "2026-12-01",
			included:  false,
		},
		{
			name:      "start of the Argentina day is included",
			createdAt: "2026-12-01 03:00:00", // 2026-12-01 00:00 America/Argentina/Buenos_Aires
			start:     "2026-12-01",
			end:       "2026-12-01",
			included:  true,
		},
		{
			name:      "start of the next Argentina day is excluded",
			createdAt: "2026-12-02 03:00:00", // 2026-12-02 00:00 America/Argentina/Buenos_Aires
			start:     "2026-12-01",
			end:       "2026-12-01",
			included:  false,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			service := newTestService(t)
			orderID := seedExportOrder(
				t, service.DB, testCase.createdAt, true, "ARS", 100, "Argentina",
			)

			file, _ := buildExport(t, service, testCase.start, testCase.end)
			rows := sheetRowCount(t, file, exportOrdersSheet)

			if !testCase.included {
				if rows != 1 {
					t.Fatalf("orders sheet rows = %d, want only header", rows)
				}
				return
			}

			if rows != 2 {
				t.Fatalf("orders sheet rows = %d, want header + 1 order", rows)
			}
			if got := cellValue(t, file, exportOrdersSheet, "A2"); got != strconv.FormatInt(orderID, 10) {
				t.Fatalf("exported order = %s, want %d", got, orderID)
			}
		})
	}
}

func TestExportOrdersIncludesBothArgentinaBoundaryDates(t *testing.T) {
	service := newTestService(t)

	firstDayID := seedExportOrder(
		t, service.DB, "2026-11-01 03:00:00", true, "ARS", 100, "First day",
	) // 2026-11-01 00:00 America/Argentina/Buenos_Aires
	lastDayID := seedExportOrder(
		t, service.DB, "2026-11-03 02:59:59", true, "ARS", 100, "Last day",
	) // 2026-11-02 23:59:59 America/Argentina/Buenos_Aires
	seedExportOrder(
		t, service.DB, "2026-11-03 03:00:00", true, "ARS", 100, "After",
	) // 2026-11-03 00:00 America/Argentina/Buenos_Aires

	file, _ := buildExport(t, service, "2026-11-01", "2026-11-02")

	if got := sheetRowCount(t, file, exportOrdersSheet); got != 3 {
		t.Fatalf("orders sheet rows = %d, want header + 2 orders", got)
	}
	if got := cellValue(t, file, exportOrdersSheet, "A2"); got != strconv.FormatInt(firstDayID, 10) {
		t.Fatalf("first exported order = %s, want %d", got, firstDayID)
	}
	if got := cellValue(t, file, exportOrdersSheet, "A3"); got != strconv.FormatInt(lastDayID, 10) {
		t.Fatalf("last exported order = %s, want %d", got, lastDayID)
	}
	if got := cellValue(t, file, exportOrdersSheet, "A4"); got != "" {
		t.Fatalf("out-of-period order leaked into export: %s", got)
	}
}

func TestExportOrdersEmptyArgentinaPeriod(t *testing.T) {
	service := newTestService(t)

	seedExportOrder(
		t, service.DB, "2026-12-01 03:00:00", true, "ARS", 100, "Outside",
	) // start of 2026-12-01 in Argentina, outside the November period

	file, _ := buildExport(t, service, "2026-11-01", "2026-11-30")

	for _, sheet := range []string{
		exportOrdersSheet,
		exportOrderItemsSheet,
		exportIngredientsSheet,
	} {
		if got := sheetRowCount(t, file, sheet); got != 1 {
			t.Fatalf("%s rows = %d, want only header", sheet, got)
		}
	}

	summary := summaryValues(t, file)
	if got := summary["Общее количество заказов"]; got != "0" {
		t.Fatalf("empty order count = %q, want 0", got)
	}
}

func TestExportPeriodBoundsUseArgentinaTimeZone(t *testing.T) {
	location, err := time.LoadLocation(exportTimeZone)
	if err != nil {
		t.Fatalf("load %s: %v", exportTimeZone, err)
	}

	_, offset := time.Date(2026, time.December, 1, 12, 0, 0, 0, location).Zone()
	if offset != -3*60*60 {
		t.Fatalf("Argentina offset = %d seconds, want -10800", offset)
	}

	start := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)

	startBound, endBound, err := exportPeriodBounds(start, end)
	if err != nil {
		t.Fatalf("build export period bounds: %v", err)
	}
	if startBound != "2026-12-01 03:00:00" {
		t.Fatalf("start bound = %q, want 2026-12-01 03:00:00", startBound)
	}
	if endBound != "2026-12-02 03:00:00" {
		t.Fatalf("end bound = %q, want 2026-12-02 03:00:00", endBound)
	}
}
