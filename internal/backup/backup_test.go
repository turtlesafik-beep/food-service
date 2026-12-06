package backup

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"food-service/internal/database"
	"food-service/internal/maintenance"
	"food-service/internal/orders"
	"food-service/internal/settings"
)

type testEnv struct {
	service   *Service
	db        *sql.DB
	dbPath    string
	uploadDir string
}

func newTestEnv(t *testing.T, maxArchive int64) *testEnv {
	t.Helper()

	root := t.TempDir()
	dbPath := filepath.Join(root, "data", "orders.db")
	db, err := database.ConnectAt(dbPath)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	if err := database.InitSchema(db); err != nil {
		t.Fatalf("init test schema: %v", err)
	}

	uploadDir := filepath.Join(root, "uploads", "dishes")
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		t.Fatalf("create upload dir: %v", err)
	}

	service, err := NewService(Config{
		DB:              db,
		DBPath:          dbPath,
		UploadDir:       uploadDir,
		TempDir:         filepath.Join(root, "data", "tmp"),
		MaxArchiveBytes: maxArchive,
	}, maintenance.New())
	if err != nil {
		t.Fatalf("create backup service: %v", err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	return &testEnv{service: service, db: db, dbPath: dbPath, uploadDir: uploadDir}
}

func seedData(t *testing.T, env *testEnv, photoName string) int64 {
	t.Helper()

	ingredientResult, err := env.db.Exec(
		`INSERT INTO ingredients (name, name_key, unit) VALUES ('Свёкла', 'свёкла', 'g')`,
	)
	if err != nil {
		t.Fatalf("insert ingredient: %v", err)
	}
	ingredientID, _ := ingredientResult.LastInsertId()

	photoURL := ""
	if photoName != "" {
		photoURL = photoURLPrefix + photoName
	}
	dishResult, err := env.db.Exec(
		`INSERT INTO dishes (name, description, weight_grams, price, is_available, menu_type, emoji, photo_url)
		 VALUES ('Борщ', 'Тестовый борщ', 250, 300, 1, 'home', '🍲', ?)`,
		photoURL,
	)
	if err != nil {
		t.Fatalf("insert dish: %v", err)
	}
	dishID, _ := dishResult.LastInsertId()

	if _, err := env.db.Exec(
		`INSERT INTO dish_ingredients (dish_id, ingredient_id, quantity) VALUES (?, ?, 100)`,
		dishID, ingredientID,
	); err != nil {
		t.Fatalf("insert recipe: %v", err)
	}

	categoryResult, err := env.db.Exec(
		`INSERT INTO categories (name, name_key, menu_type) VALUES ('Супы', 'супы', 'home')`,
	)
	if err != nil {
		t.Fatalf("insert category: %v", err)
	}
	categoryID, _ := categoryResult.LastInsertId()
	if _, err := env.db.Exec(
		`INSERT INTO dish_categories (dish_id, category_id) VALUES (?, ?)`,
		dishID, categoryID,
	); err != nil {
		t.Fatalf("insert dish category: %v", err)
	}

	orderResult, err := env.db.Exec(
		`INSERT INTO orders (token_hash, token, customer_name, customer_phone, comment)
		 VALUES ('hash-1', 'token-1', 'Иван', '+79990000000', 'тест')`,
	)
	if err != nil {
		t.Fatalf("insert order: %v", err)
	}
	orderID, _ := orderResult.LastInsertId()

	itemResult, err := env.db.Exec(
		`INSERT INTO order_items (order_id, dish_id, dish_name, weight_grams, quantity, unit_price)
		 VALUES (?, ?, 'Борщ', 250, 2, 300)`,
		orderID, dishID,
	)
	if err != nil {
		t.Fatalf("insert order item: %v", err)
	}
	itemID, _ := itemResult.LastInsertId()
	if _, err := env.db.Exec(
		`INSERT INTO order_ingredients (order_item_id, ingredient_name, unit, quantity)
		 VALUES (?, 'Свёкла', 'g', 200)`,
		itemID,
	); err != nil {
		t.Fatalf("insert order ingredient: %v", err)
	}

	if _, err := env.db.Exec(
		`INSERT INTO notification_outbox (order_id, recipient_id, status) VALUES (?, 42, 'sent')`,
		orderID,
	); err != nil {
		t.Fatalf("insert outbox: %v", err)
	}

	return dishID
}

func writePhoto(t *testing.T, dir, name string, data []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
		t.Fatalf("write photo: %v", err)
	}
}

func buildArchive(t *testing.T, service *Service) []byte {
	t.Helper()

	summary, err := service.PrepareBackup()
	if err != nil {
		t.Fatalf("prepare backup: %v", err)
	}
	var buffer bytes.Buffer
	if err := service.WriteArchive(context.Background(), summary.ID, &buffer); err != nil {
		t.Fatalf("write archive: %v", err)
	}
	return buffer.Bytes()
}

func validateArchive(t *testing.T, service *Service, data []byte) restoreSummary {
	t.Helper()
	summary, err := service.ValidateRestore(context.Background(), bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("validate archive: %v", err)
	}
	return summary
}

func readArchiveEntry(t *testing.T, data []byte, name string) []byte {
	t.Helper()
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("open archive: %v", err)
	}
	for _, file := range reader.File {
		if file.Name != name {
			continue
		}
		handle, err := file.Open()
		if err != nil {
			t.Fatalf("open %s: %v", name, err)
		}
		defer handle.Close()
		result, err := io.ReadAll(handle)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		return result
	}
	t.Fatalf("entry %s not found", name)
	return nil
}

func rewriteZip(t *testing.T, data []byte, replacements map[string][]byte, extra map[string][]byte) []byte {
	t.Helper()
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("open archive: %v", err)
	}

	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for _, file := range reader.File {
		if _, skip := replacements[file.Name]; skip {
			continue
		}
		header := &zip.FileHeader{Name: file.Name, Method: file.Method}
		entry, err := writer.CreateHeader(header)
		if err != nil {
			t.Fatalf("create %s: %v", file.Name, err)
		}
		handle, err := file.Open()
		if err != nil {
			t.Fatalf("open %s: %v", file.Name, err)
		}
		if _, err := io.Copy(entry, handle); err != nil {
			t.Fatalf("copy %s: %v", file.Name, err)
		}
		handle.Close()
	}
	for name, content := range replacements {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatalf("create replacement %s: %v", name, err)
		}
		entry.Write(content)
	}
	for name, content := range extra {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatalf("create extra %s: %v", name, err)
		}
		entry.Write(content)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close archive: %v", err)
	}
	return buffer.Bytes()
}

func removeZipEntries(t *testing.T, data []byte, names ...string) []byte {
	t.Helper()
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("open archive: %v", err)
	}
	remove := make(map[string]bool)
	for _, name := range names {
		remove[name] = true
	}

	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for _, file := range reader.File {
		if remove[file.Name] {
			continue
		}
		header := &zip.FileHeader{Name: file.Name, Method: file.Method}
		entry, err := writer.CreateHeader(header)
		if err != nil {
			t.Fatalf("create %s: %v", file.Name, err)
		}
		handle, err := file.Open()
		if err != nil {
			t.Fatalf("open %s: %v", file.Name, err)
		}
		if _, err := io.Copy(entry, handle); err != nil {
			t.Fatalf("copy %s: %v", file.Name, err)
		}
		handle.Close()
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close archive: %v", err)
	}
	return buffer.Bytes()
}

func TestBackupSnapshotIsConsistentAndExcludesOutbox(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	var journalMode string
	if err := env.db.QueryRow(`PRAGMA journal_mode`).Scan(&journalMode); err != nil {
		t.Fatalf("read journal mode: %v", err)
	}
	if strings.ToLower(journalMode) != "wal" {
		t.Fatalf("expected WAL, got %s", journalMode)
	}

	archive := buildArchive(t, env.service)

	manifestData := readArchiveEntry(t, archive, "manifest.json")
	var value manifest
	if err := json.Unmarshal(manifestData, &value); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	if value.Counts["orders"] != 1 || value.Counts["dishes"] != 1 {
		t.Fatalf("unexpected manifest counts: %#v", value.Counts)
	}
	if len(value.Photos) != 1 || value.Photos[0].Name != "photo.jpg" {
		t.Fatalf("unexpected photos: %#v", value.Photos)
	}

	dbData := readArchiveEntry(t, archive, "database/orders.db")
	dbPath := filepath.Join(t.TempDir(), "archive.db")
	if err := os.WriteFile(dbPath, dbData, 0o600); err != nil {
		t.Fatalf("write archive db: %v", err)
	}
	archiveDB, err := openSQLite(dbPath, false)
	if err != nil {
		t.Fatalf("open archive db: %v", err)
	}
	defer archiveDB.Close()

	outboxExists, err := tableExists(context.Background(), archiveDB, "notification_outbox")
	if err != nil {
		t.Fatalf("check outbox table: %v", err)
	}
	if outboxExists {
		t.Fatalf("notification_outbox table leaked into archive")
	}

	settingsExists, err := tableExists(context.Background(), archiveDB, "site_settings")
	if err != nil {
		t.Fatalf("check site settings table: %v", err)
	}
	if settingsExists {
		t.Fatalf("site_settings table leaked into archive")
	}

	var ordersCount int
	if err := archiveDB.QueryRow(`SELECT COUNT(*) FROM orders`).Scan(&ordersCount); err != nil {
		t.Fatalf("count orders: %v", err)
	}
	if ordersCount != 1 {
		t.Fatalf("expected 1 order in archive, got %d", ordersCount)
	}

	names := make(map[string]bool)
	reader, _ := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	for _, file := range reader.File {
		names[file.Name] = true
	}
	for _, forbidden := range []string{".env", "docker-compose.yml", "nginx/default.conf"} {
		if names[forbidden] {
			t.Fatalf("forbidden file %s in archive", forbidden)
		}
	}

	// A snapshot is a point-in-time view; later writes must not change it.
	if _, err := env.db.Exec(`INSERT INTO orders (token_hash, token) VALUES ('hash-2', 'token-2')`); err != nil {
		t.Fatalf("insert later order: %v", err)
	}
}

func TestRestoreRoundTripClearsOutboxAndAllowsNewOrders(t *testing.T) {
	env := newTestEnv(t, 0)
	dishID := seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	if _, err := env.db.Exec(
		`UPDATE site_settings SET show_prices = 0, currency = 'USD' WHERE id = 1`,
	); err != nil {
		t.Fatalf("update site settings: %v", err)
	}

	archive := buildArchive(t, env.service)

	// Change current data and photos after the archive was created.
	if _, err := env.db.Exec(`UPDATE dishes SET name = 'Изменённый борщ' WHERE id = ?`, dishID); err != nil {
		t.Fatalf("update dish: %v", err)
	}
	if _, err := env.db.Exec(`INSERT INTO orders (token_hash, token) VALUES ('hash-current', 'token-current')`); err != nil {
		t.Fatalf("insert current order: %v", err)
	}
	writePhoto(t, env.uploadDir, "current.jpg", []byte("current-photo"))

	summary := validateArchive(t, env.service, archive)
	if summary.Counts["orders"] != 1 || summary.Counts["dishes"] != 1 {
		t.Fatalf("unexpected summary: %#v", summary.Counts)
	}
	if summary.PhotoCount != 1 {
		t.Fatalf("unexpected photo count: %d", summary.PhotoCount)
	}

	backupSummary, err := env.service.PrepareBackup()
	if err != nil {
		t.Fatalf("prepare safety backup: %v", err)
	}
	var safety bytes.Buffer
	if err := env.service.WriteArchive(context.Background(), backupSummary.ID, &safety); err != nil {
		t.Fatalf("write safety backup: %v", err)
	}
	if _, err := env.service.ConfirmBackup(backupSummary.ID); err != nil {
		t.Fatalf("confirm safety backup: %v", err)
	}

	if _, err := env.service.ApplyRestore(
		context.Background(), summary.ID, "ЗАМЕНИТЬ ДАННЫЕ", backupSummary.ID,
	); err != nil {
		t.Fatalf("apply restore: %v", err)
	}

	var name string
	if err := env.db.QueryRow(`SELECT name FROM dishes WHERE id = ?`, dishID).Scan(&name); err != nil {
		t.Fatalf("read restored dish: %v", err)
	}
	if name != "Борщ" {
		t.Fatalf("dish was not restored: %q", name)
	}

	var showPrices int
	var currency string
	if err := env.db.QueryRow(
		`SELECT show_prices, currency FROM site_settings WHERE id = 1`,
	).Scan(&showPrices, &currency); err != nil {
		t.Fatalf("read site settings after restore: %v", err)
	}
	if showPrices != 0 || currency != "USD" {
		t.Fatalf("site settings changed by restore: show_prices=%d currency=%q", showPrices, currency)
	}

	var ordersCount, outboxCount int
	if err := env.db.QueryRow(`SELECT COUNT(*) FROM orders`).Scan(&ordersCount); err != nil {
		t.Fatalf("count orders: %v", err)
	}
	if err := env.db.QueryRow(`SELECT COUNT(*) FROM notification_outbox`).Scan(&outboxCount); err != nil {
		t.Fatalf("count outbox: %v", err)
	}
	if ordersCount != 1 {
		t.Fatalf("expected restored order count 1, got %d", ordersCount)
	}
	if outboxCount != 0 {
		t.Fatalf("expected outbox to be cleared, got %d", outboxCount)
	}

	entries, err := os.ReadDir(env.uploadDir)
	if err != nil {
		t.Fatalf("read upload dir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "photo.jpg" {
		t.Fatalf("photos were not replaced: %#v", entries)
	}

	// The application must continue to work and create outbox rows for new
	// orders after a restore.
	orderService := &orders.Service{DB: env.db}
	notifier := &testNotifier{db: env.db}
	orderService.Notifications = notifier
	if _, err := orderService.CreateOrder(orders.CreateOrderRequest{
		CustomerName:  "После восстановления",
		CustomerPhone: "+79991112233",
		Buyer:         orders.BuyerCompany,
		Items:         []orders.OrderItemInput{{DishID: dishID, Quantity: 1}},
	}); err != nil {
		t.Fatalf("create order after restore: %v", err)
	}
	if err := env.db.QueryRow(`SELECT COUNT(*) FROM notification_outbox`).Scan(&outboxCount); err != nil {
		t.Fatalf("count new outbox: %v", err)
	}
	if outboxCount == 0 {
		t.Fatalf("new order did not create a notification")
	}
}

func TestBackupAndRestoreIncludesGlobalSiteSettings(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	if _, err := env.db.Exec(`
		UPDATE site_settings
		SET show_prices = 0,
		    currency = 'USD',
		    brand_name = 'Шеф на кухне',
		    coverage_json = '["palermo","belgrano"]'
		WHERE id = 1
	`); err != nil {
		t.Fatalf("update site settings: %v", err)
	}

	archive := buildArchive(t, env.service)

	var archived manifest
	if err := json.Unmarshal(readArchiveEntry(t, archive, "manifest.json"), &archived); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	if archived.SiteSettings == nil {
		t.Fatal("manifest has no global site settings")
	}
	if archived.SiteSettings.ShowPrices == nil || *archived.SiteSettings.ShowPrices {
		t.Fatalf("archived show_prices = %#v, want false", archived.SiteSettings.ShowPrices)
	}
	if archived.SiteSettings.Currency == nil || *archived.SiteSettings.Currency != "USD" {
		t.Fatalf("archived currency = %#v, want USD", archived.SiteSettings.Currency)
	}
	if archived.SiteSettings.BrandName == nil || *archived.SiteSettings.BrandName != "Шеф на кухне" {
		t.Fatalf("archived brand name = %#v", archived.SiteSettings.BrandName)
	}
	if !archived.SiteSettings.CoverageConfigured {
		t.Fatal("archived coverage should be marked as configured")
	}
	if !reflect.DeepEqual(archived.SiteSettings.CoverageZones, []string{"palermo", "belgrano"}) {
		t.Fatalf("archived coverage zones = %#v", archived.SiteSettings.CoverageZones)
	}

	// Simulate a fresh installation that still has only schema defaults.
	if _, err := env.db.Exec(`
		UPDATE site_settings
		SET show_prices = 1,
		    currency = 'RUB',
		    brand_name = ?,
		    coverage_json = ''
		WHERE id = 1
	`, settings.DefaultBrandName); err != nil {
		t.Fatalf("reset site settings to defaults: %v", err)
	}

	applyArchive(t, env, archive)

	var (
		showPrices   int
		currency     string
		brandName    string
		coverageJSON string
	)
	if err := env.db.QueryRow(`
		SELECT show_prices, currency, brand_name, coverage_json
		FROM site_settings
		WHERE id = 1
	`).Scan(&showPrices, &currency, &brandName, &coverageJSON); err != nil {
		t.Fatalf("read restored site settings: %v", err)
	}
	if showPrices != 0 || currency != "USD" {
		t.Fatalf("restored display settings = show %d, currency %q", showPrices, currency)
	}
	if brandName != "Шеф на кухне" {
		t.Fatalf("restored brand name = %q", brandName)
	}
	if zones := settings.ParseCoverageZones(coverageJSON); !reflect.DeepEqual(zones, []string{"palermo", "belgrano"}) {
		t.Fatalf("restored coverage zones = %#v", zones)
	}
}

func TestRestoreKeepsCustomizedGlobalSiteSettings(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	if _, err := env.db.Exec(`
		UPDATE site_settings
		SET show_prices = 0,
		    currency = 'USD',
		    brand_name = 'Архивный бренд',
		    coverage_json = '["palermo"]'
		WHERE id = 1
	`); err != nil {
		t.Fatalf("update archived site settings: %v", err)
	}
	archive := buildArchive(t, env.service)

	// The live site was customised differently after the archive was created.
	if _, err := env.db.Exec(`
		UPDATE site_settings
		SET show_prices = 1,
		    currency = 'ARS',
		    brand_name = 'Текущий бренд',
		    coverage_json = '["belgrano"]'
		WHERE id = 1
	`); err != nil {
		t.Fatalf("update current site settings: %v", err)
	}

	applyArchive(t, env, archive)

	var (
		showPrices   int
		currency     string
		brandName    string
		coverageJSON string
	)
	if err := env.db.QueryRow(`
		SELECT show_prices, currency, brand_name, coverage_json
		FROM site_settings
		WHERE id = 1
	`).Scan(&showPrices, &currency, &brandName, &coverageJSON); err != nil {
		t.Fatalf("read site settings after restore: %v", err)
	}
	if showPrices != 1 || currency != "ARS" {
		t.Fatalf("customized display settings were overwritten: show %d, currency %q", showPrices, currency)
	}
	if brandName != "Текущий бренд" {
		t.Fatalf("customized brand name was overwritten: %q", brandName)
	}
	if zones := settings.ParseCoverageZones(coverageJSON); !reflect.DeepEqual(zones, []string{"belgrano"}) {
		t.Fatalf("customized coverage zones were overwritten: %#v", zones)
	}
}

func TestRestoreOldArchiveWithoutSiteSettingsKeepsCurrentSettings(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	archive := buildArchive(t, env.service)

	// Simulate an archive created before global settings were added to the
	// manifest.
	var manifestValue manifest
	if err := json.Unmarshal(readArchiveEntry(t, archive, "manifest.json"), &manifestValue); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	manifestValue.SiteSettings = nil
	manifestData, err := json.Marshal(manifestValue)
	if err != nil {
		t.Fatalf("encode old manifest: %v", err)
	}
	archive = rewriteZip(t, archive, map[string][]byte{"manifest.json": manifestData}, nil)

	if _, err := env.db.Exec(`
		UPDATE site_settings
		SET show_prices = 0,
		    currency = 'ARS',
		    brand_name = 'Текущий бренд',
		    coverage_json = '["belgrano"]'
		WHERE id = 1
	`); err != nil {
		t.Fatalf("update current site settings: %v", err)
	}

	applyArchive(t, env, archive)

	var (
		showPrices   int
		currency     string
		brandName    string
		coverageJSON string
	)
	if err := env.db.QueryRow(`
		SELECT show_prices, currency, brand_name, coverage_json
		FROM site_settings
		WHERE id = 1
	`).Scan(&showPrices, &currency, &brandName, &coverageJSON); err != nil {
		t.Fatalf("read site settings after old restore: %v", err)
	}
	if showPrices != 0 || currency != "ARS" {
		t.Fatalf("old archive changed display settings: show %d, currency %q", showPrices, currency)
	}
	if brandName != "Текущий бренд" {
		t.Fatalf("old archive changed brand name: %q", brandName)
	}
	if zones := settings.ParseCoverageZones(coverageJSON); !reflect.DeepEqual(zones, []string{"belgrano"}) {
		t.Fatalf("old archive changed coverage zones: %#v", zones)
	}
}

func TestBackupAndRestoreIncludesSiteLogo(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))
	writePhoto(t, env.uploadDir, "site-logo.svg", []byte("transparent-svg-data"))

	logoURL := "/media/dishes/site-logo.svg"
	if _, err := env.db.Exec(
		`UPDATE site_settings SET logo_url = ?, show_logo = 1 WHERE id = 1`,
		logoURL,
	); err != nil {
		t.Fatalf("save logo settings: %v", err)
	}

	archive := buildArchive(t, env.service)

	var archived manifest
	if err := json.Unmarshal(readArchiveEntry(t, archive, "manifest.json"), &archived); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	if archived.Branding == nil || archived.Branding.LogoURL != logoURL || !archived.Branding.ShowLogo {
		t.Fatalf("manifest branding = %#v", archived.Branding)
	}
	if data := readArchiveEntry(t, archive, "uploads/dishes/site-logo.svg"); string(data) != "transparent-svg-data" {
		t.Fatalf("logo file was not archived: %q", data)
	}

	// Replace the live logo and hide it before restoring the archive.
	writePhoto(t, env.uploadDir, "current-logo.png", []byte("current-logo"))
	if _, err := env.db.Exec(
		`UPDATE site_settings SET logo_url = '/media/dishes/current-logo.png', show_logo = 0 WHERE id = 1`,
	); err != nil {
		t.Fatalf("replace live logo settings: %v", err)
	}

	summary := validateArchive(t, env.service, archive)
	if summary.PhotoCount != 2 {
		t.Fatalf("photo count = %d, want archived photo and logo", summary.PhotoCount)
	}

	backupSummary, err := env.service.PrepareBackup()
	if err != nil {
		t.Fatalf("prepare safety backup: %v", err)
	}
	var safety bytes.Buffer
	if err := env.service.WriteArchive(context.Background(), backupSummary.ID, &safety); err != nil {
		t.Fatalf("write safety backup: %v", err)
	}
	if _, err := env.service.ConfirmBackup(backupSummary.ID); err != nil {
		t.Fatalf("confirm safety backup: %v", err)
	}
	if _, err := env.service.ApplyRestore(
		context.Background(), summary.ID, "ЗАМЕНИТЬ ДАННЫЕ", backupSummary.ID,
	); err != nil {
		t.Fatalf("apply restore: %v", err)
	}

	var restoredLogo string
	var restoredShow int
	if err := env.db.QueryRow(
		`SELECT logo_url, show_logo FROM site_settings WHERE id = 1`,
	).Scan(&restoredLogo, &restoredShow); err != nil {
		t.Fatalf("read restored branding: %v", err)
	}
	if restoredLogo != logoURL || restoredShow != 1 {
		t.Fatalf("restored branding = %q/%d, want %q/1", restoredLogo, restoredShow, logoURL)
	}
	if data, err := os.ReadFile(filepath.Join(env.uploadDir, "site-logo.svg")); err != nil || string(data) != "transparent-svg-data" {
		t.Fatalf("restored logo file missing or changed: %q, %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(env.uploadDir, "current-logo.png")); !os.IsNotExist(err) {
		t.Fatalf("current logo survived restore")
	}
}

func TestBackupAndRestoreIncludesHeroPhoto(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))
	writePhoto(t, env.uploadDir, "hero-photo.jpg", []byte("hero-photo-data"))

	heroPhotoURL := "/media/dishes/hero-photo.jpg"
	if _, err := env.db.Exec(
		`UPDATE site_settings SET hero_photo_url = ? WHERE id = 1`,
		heroPhotoURL,
	); err != nil {
		t.Fatalf("save hero photo settings: %v", err)
	}

	archive := buildArchive(t, env.service)

	var archived manifest
	if err := json.Unmarshal(readArchiveEntry(t, archive, "manifest.json"), &archived); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	if archived.Branding == nil || archived.Branding.HeroPhotoURL != heroPhotoURL {
		t.Fatalf("manifest branding = %#v", archived.Branding)
	}
	if data := readArchiveEntry(t, archive, "uploads/dishes/hero-photo.jpg"); string(data) != "hero-photo-data" {
		t.Fatalf("hero photo was not archived: %q", data)
	}

	// Replace the live photo before restoring the archive.
	writePhoto(t, env.uploadDir, "current-hero.jpg", []byte("current-hero"))
	if _, err := env.db.Exec(
		`UPDATE site_settings SET hero_photo_url = '/media/dishes/current-hero.jpg' WHERE id = 1`,
	); err != nil {
		t.Fatalf("replace live hero photo settings: %v", err)
	}

	summary := validateArchive(t, env.service, archive)
	if summary.PhotoCount != 2 {
		t.Fatalf("photo count = %d, want archived dish photo and hero photo", summary.PhotoCount)
	}

	backupSummary, err := env.service.PrepareBackup()
	if err != nil {
		t.Fatalf("prepare safety backup: %v", err)
	}
	var safety bytes.Buffer
	if err := env.service.WriteArchive(context.Background(), backupSummary.ID, &safety); err != nil {
		t.Fatalf("write safety backup: %v", err)
	}
	if _, err := env.service.ConfirmBackup(backupSummary.ID); err != nil {
		t.Fatalf("confirm safety backup: %v", err)
	}
	if _, err := env.service.ApplyRestore(
		context.Background(), summary.ID, "ЗАМЕНИТЬ ДАННЫЕ", backupSummary.ID,
	); err != nil {
		t.Fatalf("apply restore: %v", err)
	}

	var restoredHero string
	if err := env.db.QueryRow(
		`SELECT hero_photo_url FROM site_settings WHERE id = 1`,
	).Scan(&restoredHero); err != nil {
		t.Fatalf("read restored hero photo: %v", err)
	}
	if restoredHero != heroPhotoURL {
		t.Fatalf("restored hero photo = %q, want %q", restoredHero, heroPhotoURL)
	}
	if data, err := os.ReadFile(filepath.Join(env.uploadDir, "hero-photo.jpg")); err != nil || string(data) != "hero-photo-data" {
		t.Fatalf("restored hero photo file missing or changed: %q, %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(env.uploadDir, "current-hero.jpg")); !os.IsNotExist(err) {
		t.Fatalf("current hero photo survived restore")
	}
}

func TestBackupAndRestoreIncludesGallery(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	if err := os.MkdirAll(env.service.cfg.GalleryDir, 0o755); err != nil {
		t.Fatalf("create gallery dir: %v", err)
	}
	writePhoto(t, env.service.cfg.GalleryDir, "event.jpg", []byte("event-photo"))
	if _, err := env.db.Exec(
		`INSERT INTO gallery_photos (filename, description, sort_order) VALUES ('event.jpg', 'Свадебный банкет', -1)`,
	); err != nil {
		t.Fatalf("insert gallery photo: %v", err)
	}

	archive := buildArchive(t, env.service)

	var archived manifest
	if err := json.Unmarshal(readArchiveEntry(t, archive, "manifest.json"), &archived); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	if len(archived.Gallery) != 1 || archived.Gallery[0].Name != "event.jpg" {
		t.Fatalf("unexpected gallery manifest: %#v", archived.Gallery)
	}
	if archived.Counts["gallery_photos"] != 1 {
		t.Fatalf("gallery count = %d, want 1", archived.Counts["gallery_photos"])
	}
	if data := readArchiveEntry(t, archive, "uploads/gallery/event.jpg"); string(data) != "event-photo" {
		t.Fatalf("gallery file was not archived: %q", data)
	}

	// Change the live gallery before restoring the archive: the new photo and
	// the changed description must both disappear.
	writePhoto(t, env.service.cfg.GalleryDir, "current.jpg", []byte("current-photo"))
	if _, err := env.db.Exec(
		`UPDATE gallery_photos SET description = 'Новое описание' WHERE filename = 'event.jpg'`,
	); err != nil {
		t.Fatalf("change gallery description: %v", err)
	}
	if _, err := env.db.Exec(
		`INSERT INTO gallery_photos (filename, description, sort_order) VALUES ('current.jpg', 'Новая фотография', -2)`,
	); err != nil {
		t.Fatalf("insert current gallery photo: %v", err)
	}

	summary := validateArchive(t, env.service, archive)
	if summary.GalleryCount != 1 {
		t.Fatalf("summary gallery count = %d, want 1", summary.GalleryCount)
	}

	backupSummary, err := env.service.PrepareBackup()
	if err != nil {
		t.Fatalf("prepare safety backup: %v", err)
	}
	var safety bytes.Buffer
	if err := env.service.WriteArchive(context.Background(), backupSummary.ID, &safety); err != nil {
		t.Fatalf("write safety backup: %v", err)
	}
	if _, err := env.service.ConfirmBackup(backupSummary.ID); err != nil {
		t.Fatalf("confirm safety backup: %v", err)
	}
	if _, err := env.service.ApplyRestore(
		context.Background(), summary.ID, "ЗАМЕНИТЬ ДАННЫЕ", backupSummary.ID,
	); err != nil {
		t.Fatalf("apply restore: %v", err)
	}

	var (
		count       int
		description string
		order       int64
	)
	if err := env.db.QueryRow(`SELECT COUNT(*) FROM gallery_photos`).Scan(&count); err != nil {
		t.Fatalf("count restored gallery: %v", err)
	}
	if count != 1 {
		t.Fatalf("restored gallery rows = %d, want 1", count)
	}
	if err := env.db.QueryRow(
		`SELECT description, sort_order FROM gallery_photos WHERE filename = 'event.jpg'`,
	).Scan(&description, &order); err != nil {
		t.Fatalf("read restored gallery row: %v", err)
	}
	if description != "Свадебный банкет" || order != -1 {
		t.Fatalf("restored description/order = %q/%d", description, order)
	}
	if data, err := os.ReadFile(filepath.Join(env.service.cfg.GalleryDir, "event.jpg")); err != nil || string(data) != "event-photo" {
		t.Fatalf("restored gallery file missing or changed: %q, %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(env.service.cfg.GalleryDir, "current.jpg")); !os.IsNotExist(err) {
		t.Fatalf("current gallery photo survived restore")
	}
}

func TestRestoreOldArchiveWithoutGalleryClearsCurrentGallery(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	archive := buildArchive(t, env.service)

	// Simulate an archive created before the gallery feature: its database has
	// no gallery table, the manifest has no gallery data, and no gallery files
	// are present in the ZIP.
	oldDBData := readArchiveEntry(t, archive, "database/orders.db")
	oldDBPath := filepath.Join(t.TempDir(), "old.db")
	if err := os.WriteFile(oldDBPath, oldDBData, 0o600); err != nil {
		t.Fatalf("write old database: %v", err)
	}
	db, err := openSQLite(oldDBPath, true)
	if err != nil {
		t.Fatalf("open old database: %v", err)
	}
	if _, err := db.Exec(`DROP TABLE gallery_photos`); err != nil {
		db.Close()
		t.Fatalf("drop gallery table: %v", err)
	}
	fingerprint, err := schemaFingerprint(context.Background(), db)
	if err != nil {
		db.Close()
		t.Fatalf("fingerprint old database: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close old database: %v", err)
	}
	oldDBData, err = os.ReadFile(oldDBPath)
	if err != nil {
		t.Fatalf("read old database: %v", err)
	}
	oldDBInfo, err := fileInfo(oldDBPath)
	if err != nil {
		t.Fatalf("stat old database: %v", err)
	}

	var manifestValue manifest
	if err := json.Unmarshal(readArchiveEntry(t, archive, "manifest.json"), &manifestValue); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	manifestValue.Gallery = nil
	manifestValue.SchemaFingerprint = fingerprint
	manifestValue.Database.Size = oldDBInfo.Size()
	manifestValue.Database.SHA256 = oldDBInfo.hash
	delete(manifestValue.Counts, "gallery_photos")
	manifestData, err := json.Marshal(manifestValue)
	if err != nil {
		t.Fatalf("encode old manifest: %v", err)
	}

	archive = rewriteZip(t, archive, map[string][]byte{
		"manifest.json":      manifestData,
		"database/orders.db": oldDBData,
	}, nil)

	// The current installation has gallery data that must be cleared.
	if err := os.MkdirAll(env.service.cfg.GalleryDir, 0o755); err != nil {
		t.Fatalf("create gallery dir: %v", err)
	}
	writePhoto(t, env.service.cfg.GalleryDir, "current.jpg", []byte("current-photo"))
	if _, err := env.db.Exec(
		`INSERT INTO gallery_photos (filename, description, sort_order) VALUES ('current.jpg', 'Текущая', -1)`,
	); err != nil {
		t.Fatalf("insert current gallery photo: %v", err)
	}

	summary := validateArchive(t, env.service, archive)
	if summary.GalleryCount != 0 {
		t.Fatalf("old archive gallery count = %d, want 0", summary.GalleryCount)
	}

	backupSummary, err := env.service.PrepareBackup()
	if err != nil {
		t.Fatalf("prepare safety backup: %v", err)
	}
	var safety bytes.Buffer
	if err := env.service.WriteArchive(context.Background(), backupSummary.ID, &safety); err != nil {
		t.Fatalf("write safety backup: %v", err)
	}
	if _, err := env.service.ConfirmBackup(backupSummary.ID); err != nil {
		t.Fatalf("confirm safety backup: %v", err)
	}
	if _, err := env.service.ApplyRestore(
		context.Background(), summary.ID, "ЗАМЕНИТЬ ДАННЫЕ", backupSummary.ID,
	); err != nil {
		t.Fatalf("apply old restore: %v", err)
	}

	var count int
	if err := env.db.QueryRow(`SELECT COUNT(*) FROM gallery_photos`).Scan(&count); err != nil {
		t.Fatalf("count gallery after old restore: %v", err)
	}
	if count != 0 {
		t.Fatalf("old archive left %d gallery rows, want 0", count)
	}
	entries, err := os.ReadDir(env.service.cfg.GalleryDir)
	if err != nil {
		t.Fatalf("read gallery dir: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("old archive left gallery files: %#v", entries)
	}
}

func TestRestoreOldArchiveWithoutHeroPhotoFallsBackToIllustration(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	// This archive predates the hero photo field entirely.
	archive := buildArchive(t, env.service)
	var manifestValue manifest
	if err := json.Unmarshal(readArchiveEntry(t, archive, "manifest.json"), &manifestValue); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	manifestValue.Branding = nil
	manifestData, err := json.Marshal(manifestValue)
	if err != nil {
		t.Fatalf("encode old manifest: %v", err)
	}
	archive = rewriteZip(t, archive, map[string][]byte{"manifest.json": manifestData}, nil)

	// The live installation has a hero photo that must be removed by restore.
	writePhoto(t, env.uploadDir, "current-hero.jpg", []byte("current-hero"))
	if _, err := env.db.Exec(
		`UPDATE site_settings SET hero_photo_url = '/media/dishes/current-hero.jpg' WHERE id = 1`,
	); err != nil {
		t.Fatalf("save current hero photo: %v", err)
	}

	summary := validateArchive(t, env.service, archive)
	backupSummary, err := env.service.PrepareBackup()
	if err != nil {
		t.Fatalf("prepare safety backup: %v", err)
	}
	var safety bytes.Buffer
	if err := env.service.WriteArchive(context.Background(), backupSummary.ID, &safety); err != nil {
		t.Fatalf("write safety backup: %v", err)
	}
	if _, err := env.service.ConfirmBackup(backupSummary.ID); err != nil {
		t.Fatalf("confirm safety backup: %v", err)
	}
	if _, err := env.service.ApplyRestore(
		context.Background(), summary.ID, "ЗАМЕНИТЬ ДАННЫЕ", backupSummary.ID,
	); err != nil {
		t.Fatalf("apply restore: %v", err)
	}

	var restoredHero string
	if err := env.db.QueryRow(
		`SELECT hero_photo_url FROM site_settings WHERE id = 1`,
	).Scan(&restoredHero); err != nil {
		t.Fatalf("read hero photo after old restore: %v", err)
	}
	if restoredHero != "" {
		t.Fatalf("old archive left hero photo %q, want illustration fallback", restoredHero)
	}
	if _, err := os.Stat(filepath.Join(env.uploadDir, "current-hero.jpg")); !os.IsNotExist(err) {
		t.Fatalf("old archive did not replace the live photo set")
	}
}

func TestRestoreOldArchiveWithoutLogoClearsBranding(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	// Archive from an older version: no branding object in the manifest.
	archive := buildArchive(t, env.service)
	var manifestValue manifest
	if err := json.Unmarshal(readArchiveEntry(t, archive, "manifest.json"), &manifestValue); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	manifestValue.Branding = nil
	manifestData, err := json.Marshal(manifestValue)
	if err != nil {
		t.Fatalf("encode old manifest: %v", err)
	}
	archive = rewriteZip(t, archive, map[string][]byte{"manifest.json": manifestData}, nil)

	// The live installation currently has an enabled logo.
	writePhoto(t, env.uploadDir, "current-logo.png", []byte("current-logo"))
	if _, err := env.db.Exec(
		`UPDATE site_settings SET logo_url = '/media/dishes/current-logo.png', show_logo = 1 WHERE id = 1`,
	); err != nil {
		t.Fatalf("save current logo: %v", err)
	}

	summary := validateArchive(t, env.service, archive)
	backupSummary, err := env.service.PrepareBackup()
	if err != nil {
		t.Fatalf("prepare safety backup: %v", err)
	}
	var safety bytes.Buffer
	if err := env.service.WriteArchive(context.Background(), backupSummary.ID, &safety); err != nil {
		t.Fatalf("write safety backup: %v", err)
	}
	if _, err := env.service.ConfirmBackup(backupSummary.ID); err != nil {
		t.Fatalf("confirm safety backup: %v", err)
	}
	if _, err := env.service.ApplyRestore(
		context.Background(), summary.ID, "ЗАМЕНИТЬ ДАННЫЕ", backupSummary.ID,
	); err != nil {
		t.Fatalf("apply restore: %v", err)
	}

	var restoredLogo string
	var restoredShow int
	if err := env.db.QueryRow(
		`SELECT logo_url, show_logo FROM site_settings WHERE id = 1`,
	).Scan(&restoredLogo, &restoredShow); err != nil {
		t.Fatalf("read branding after old restore: %v", err)
	}
	if restoredLogo != "" || restoredShow != 0 {
		t.Fatalf("old archive left branding %q/%d, want emoji fallback", restoredLogo, restoredShow)
	}
	if _, err := os.Stat(filepath.Join(env.uploadDir, "current-logo.png")); !os.IsNotExist(err) {
		t.Fatalf("old archive did not replace the live logo set")
	}
}

type testNotifier struct {
	db *sql.DB
}

func (n *testNotifier) EnqueueInTx(tx *sql.Tx, orderID int64) error {
	_, err := tx.Exec(
		`INSERT INTO notification_outbox (order_id, recipient_id) VALUES (?, 42)`,
		orderID,
	)
	return err
}

func (n *testNotifier) Wake() {}

func TestRejectsCorruptArchive(t *testing.T) {
	env := newTestEnv(t, 0)
	_, err := env.service.ValidateRestore(context.Background(), strings.NewReader("not a zip"), 9)
	if !errors.Is(err, ErrBadArchive) {
		t.Fatalf("expected ErrBadArchive, got %v", err)
	}
}

func TestRejectsCorruptSQLite(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "")
	archive := buildArchive(t, env.service)

	corrupt := rewriteZip(t, archive, map[string][]byte{
		"database/orders.db": []byte("definitely not sqlite"),
	}, nil)

	_, err := env.service.ValidateRestore(context.Background(), bytes.NewReader(corrupt), int64(len(corrupt)))
	if err == nil {
		t.Fatal("expected corrupt database to be rejected")
	}
}

func TestRejectsMissingReferencedPhoto(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "missing.jpg")
	writePhoto(t, env.uploadDir, "missing.jpg", []byte("photo"))
	archive := buildArchive(t, env.service)
	archive = removeZipEntries(t, archive, "uploads/dishes/missing.jpg")

	_, err := env.service.ValidateRestore(context.Background(), bytes.NewReader(archive), int64(len(archive)))
	if !errors.Is(err, ErrInvalidData) && !errors.Is(err, ErrBadArchive) {
		t.Fatalf("expected missing photo rejection, got %v", err)
	}
}

func TestRejectsPathTraversalAndOversizedArchive(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "")
	archive := buildArchive(t, env.service)

	traversal := rewriteZip(t, archive, nil, map[string][]byte{
		"../evil.jpg": []byte("evil"),
	})
	if _, err := env.service.ValidateRestore(context.Background(), bytes.NewReader(traversal), int64(len(traversal))); !errors.Is(err, ErrBadArchive) {
		t.Fatalf("expected path traversal rejection, got %v", err)
	}

	env.service.cfg.MaxArchiveBytes = 32
	_, err := env.service.ValidateRestore(context.Background(), bytes.NewReader(archive), int64(len(archive)))
	if !errors.Is(err, ErrArchiveTooBig) {
		t.Fatalf("expected archive size rejection, got %v", err)
	}
}

func TestRequiresPhraseAndConfirmedSafetyBackup(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "")
	archive := buildArchive(t, env.service)
	summary := validateArchive(t, env.service, archive)

	if _, err := env.service.ApplyRestore(context.Background(), summary.ID, "заменить данные", "none"); !errors.Is(err, ErrBadPhrase) {
		t.Fatalf("expected bad phrase rejection, got %v", err)
	}
	if _, err := env.service.ApplyRestore(context.Background(), summary.ID, "ЗАМЕНИТЬ ДАННЫЕ", "none"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected missing backup rejection, got %v", err)
	}

	backupSummary, err := env.service.PrepareBackup()
	if err != nil {
		t.Fatalf("prepare backup: %v", err)
	}
	var buffer bytes.Buffer
	if err := env.service.WriteArchive(context.Background(), backupSummary.ID, &buffer); err != nil {
		t.Fatalf("write backup: %v", err)
	}
	if _, err := env.service.ApplyRestore(context.Background(), summary.ID, "ЗАМЕНИТЬ ДАННЫЕ", backupSummary.ID); !errors.Is(err, ErrNotConfirmed) {
		t.Fatalf("expected confirmation rejection, got %v", err)
	}
}

func prepareCrashState(t *testing.T, env *testEnv, archive []byte) (*restoreSession, restoreJournal) {
	t.Helper()

	summary := validateArchive(t, env.service, archive)
	session, err := env.service.restoreSession(summary.ID)
	if err != nil {
		t.Fatalf("get restore session: %v", err)
	}

	markerName := ".restore-complete-" + session.ID
	if err := writeMarker(filepath.Join(session.PhotosDir, markerName), session.ID); err != nil {
		t.Fatalf("write marker: %v", err)
	}

	parent := filepath.Dir(env.uploadDir)
	journal := restoreJournal{
		Version:            journalVersion,
		OpID:               session.ID,
		CreatedAt:          time.Now().UTC(),
		LiveDir:            env.uploadDir,
		RollbackDir:        filepath.Join(parent, ".rollback-"+session.ID),
		StagedDir:          session.PhotosDir,
		GalleryLiveDir:     env.service.cfg.GalleryDir,
		GalleryRollbackDir: filepath.Join(parent, ".rollback-"+session.ID+"-gallery"),
		GalleryStagedDir:   session.GalleryDir,
		TempRoot:           session.TempRoot,
		PhotosRoot:         session.PhotosRoot,
		MarkerName:         markerName,
		LiveExisted:        true,
	}
	if err := writeJournal(env.service.journalPath(), journal); err != nil {
		t.Fatalf("write journal: %v", err)
	}
	return session, journal
}

func TestRecoverAfterCommitBeforeJournalCleanup(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "new.jpg")
	writePhoto(t, env.uploadDir, "new.jpg", []byte("new-photo"))
	archive := buildArchive(t, env.service)

	// Replace the live photo with an old one before the simulated restore.
	os.Remove(filepath.Join(env.uploadDir, "new.jpg"))
	writePhoto(t, env.uploadDir, "old.jpg", []byte("old-photo"))

	session, journal := prepareCrashState(t, env, archive)
	if err := os.Rename(journal.LiveDir, journal.RollbackDir); err != nil {
		t.Fatalf("rename live: %v", err)
	}
	if err := os.Rename(journal.StagedDir, journal.LiveDir); err != nil {
		t.Fatalf("install staged: %v", err)
	}
	if err := env.service.replaceDatabase(
		context.Background(),
		session.DBPath,
		session.ID,
		session.Manifest.Branding,
		session.Manifest.Contacts,
		session.Manifest.HeroCopy,
		session.Manifest.GalleryCopy,
		session.Manifest.CoverageCopy,
		session.Manifest.Steps,
		session.Manifest.StepsCopy,
		session.Manifest.SiteSettings,
	); err != nil {
		t.Fatalf("commit database: %v", err)
	}

	// Simulate a crash exactly after COMMIT: journal and rollback still exist.
	if err := env.service.RecoverOnStartup(context.Background()); err != nil {
		t.Fatalf("recover: %v", err)
	}

	entries, err := os.ReadDir(env.uploadDir)
	if err != nil {
		t.Fatalf("read photos: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "new.jpg" {
		t.Fatalf("committed photos were rolled back: %#v", entries)
	}
	if _, err := os.Stat(journal.RollbackDir); !os.IsNotExist(err) {
		t.Fatalf("rollback directory was not cleaned")
	}
	if _, err := os.Stat(env.service.journalPath()); !os.IsNotExist(err) {
		t.Fatalf("journal was not removed")
	}
}

func TestRecoverBeforeCommitRollsBackPhotos(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "new.jpg")
	writePhoto(t, env.uploadDir, "new.jpg", []byte("new-photo"))
	archive := buildArchive(t, env.service)

	os.Remove(filepath.Join(env.uploadDir, "new.jpg"))
	writePhoto(t, env.uploadDir, "old.jpg", []byte("old-photo"))

	_, journal := prepareCrashState(t, env, archive)
	if err := os.Rename(journal.LiveDir, journal.RollbackDir); err != nil {
		t.Fatalf("rename live: %v", err)
	}
	if err := os.Rename(journal.StagedDir, journal.LiveDir); err != nil {
		t.Fatalf("install staged: %v", err)
	}

	// No database COMMIT happens here.
	if err := env.service.RecoverOnStartup(context.Background()); err != nil {
		t.Fatalf("recover: %v", err)
	}

	entries, err := os.ReadDir(env.uploadDir)
	if err != nil {
		t.Fatalf("read photos: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "old.jpg" {
		t.Fatalf("old photos were not restored: %#v", entries)
	}
}

func TestRecoverBeforePhotoRenameKeepsOldPhotos(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "new.jpg")
	writePhoto(t, env.uploadDir, "new.jpg", []byte("new-photo"))
	archive := buildArchive(t, env.service)

	os.Remove(filepath.Join(env.uploadDir, "new.jpg"))
	writePhoto(t, env.uploadDir, "old.jpg", []byte("old-photo"))

	_, journal := prepareCrashState(t, env, archive)
	// Simulate a crash immediately after writing the journal.
	if err := env.service.RecoverOnStartup(context.Background()); err != nil {
		t.Fatalf("recover: %v", err)
	}

	entries, err := os.ReadDir(env.uploadDir)
	if err != nil {
		t.Fatalf("read photos: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "old.jpg" {
		t.Fatalf("old photos were changed: %#v", entries)
	}
	if _, err := os.Stat(journal.StagedDir); !os.IsNotExist(err) {
		t.Fatalf("staged photos were not cleaned")
	}
}

func TestBackupSnapshotWhileWALWritesContinue(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "")

	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			_, _ = env.db.Exec(
				`INSERT INTO orders (token_hash, token) VALUES (?, ?)`,
				fmt.Sprintf("concurrent-%d", i),
				fmt.Sprintf("token-%d", i),
			)
		}
	}()

	archive := buildArchive(t, env.service)
	close(stop)
	<-done

	summary := validateArchive(t, env.service, archive)
	if summary.Counts["orders"] < 1 {
		t.Fatalf("snapshot lost the seeded order: %#v", summary.Counts)
	}
}

func TestStartupCleansRollbackForAppliedRestoreWithoutJournal(t *testing.T) {
	env := newTestEnv(t, 0)

	applied := strings.Repeat("a", 32)
	if _, err := env.db.Exec(
		`INSERT INTO restore_state (id, restore_id) VALUES (1, ?)`,
		applied,
	); err != nil {
		t.Fatalf("write restore state: %v", err)
	}

	parent := filepath.Dir(env.uploadDir)
	rollbackDir := filepath.Join(parent, ".rollback-"+applied)
	if err := os.MkdirAll(rollbackDir, 0o755); err != nil {
		t.Fatalf("create rollback dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(rollbackDir, "photo.jpg"), []byte("old"), 0o644); err != nil {
		t.Fatalf("write rollback photo: %v", err)
	}

	// No journal: this is the leftover after a successful restore whose
	// rollback cleanup failed.
	if err := env.service.RecoverOnStartup(context.Background()); err != nil {
		t.Fatalf("recover: %v", err)
	}
	if _, err := os.Stat(rollbackDir); !os.IsNotExist(err) {
		t.Fatalf("rollback directory of applied restore was not removed")
	}
}

func TestStartupKeepsRollbackForOtherOrUnknownRestore(t *testing.T) {
	env := newTestEnv(t, 0)

	if _, err := env.db.Exec(
		`INSERT INTO restore_state (id, restore_id) VALUES (1, 'applied-operation')`,
	); err != nil {
		t.Fatalf("write restore state: %v", err)
	}

	parent := filepath.Dir(env.uploadDir)
	otherRollback := filepath.Join(parent, ".rollback-other-operation")
	if err := os.MkdirAll(otherRollback, 0o755); err != nil {
		t.Fatalf("create other rollback dir: %v", err)
	}

	if err := env.service.RecoverOnStartup(context.Background()); err != nil {
		t.Fatalf("recover: %v", err)
	}
	if _, err := os.Stat(otherRollback); err != nil {
		t.Fatalf("rollback of another operation must be kept: %v", err)
	}

	// If restore_state cannot be read, no rollback directory may be removed.
	if _, err := env.db.Exec(`DROP TABLE restore_state`); err != nil {
		t.Fatalf("drop restore state: %v", err)
	}
	unknownRollback := filepath.Join(parent, ".rollback-unknown-operation")
	if err := os.MkdirAll(unknownRollback, 0o755); err != nil {
		t.Fatalf("create unknown rollback dir: %v", err)
	}

	if err := env.service.RecoverOnStartup(context.Background()); err != nil {
		t.Fatalf("recover with unreadable state: %v", err)
	}
	if _, err := os.Stat(unknownRollback); err != nil {
		t.Fatalf("rollback must be kept when restore state is unknown: %v", err)
	}
}

func saveTestContacts(t *testing.T, db *sql.DB, contacts []settings.Contact) {
	t.Helper()

	encoded, err := settings.MarshalContacts(contacts)
	if err != nil {
		t.Fatalf("encode contacts: %v", err)
	}
	if _, err := db.Exec(
		`UPDATE site_settings SET contacts_json = ? WHERE id = 1`,
		encoded,
	); err != nil {
		t.Fatalf("save contacts: %v", err)
	}
}

func readTestContacts(t *testing.T, db *sql.DB) []settings.Contact {
	t.Helper()

	var raw string
	if err := db.QueryRow(
		`SELECT contacts_json FROM site_settings WHERE id = 1`,
	).Scan(&raw); err != nil {
		t.Fatalf("read contacts: %v", err)
	}
	return settings.ParseContacts(raw)
}

func TestBackupAndRestoreIncludesContacts(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	contacts := []settings.Contact{
		{Name: "Instagram", Value: "https://instagram.com/example", ShowQR: true},
		{Name: "WhatsApp", Value: "+5491112345678", OrderNotice: true},
		{Name: "Email", Value: "example@mail.com", ShowQR: true},
	}
	saveTestContacts(t, env.db, contacts)

	archive := buildArchive(t, env.service)

	var archived manifest
	if err := json.Unmarshal(readArchiveEntry(t, archive, "manifest.json"), &archived); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	if len(archived.Contacts) != len(contacts) {
		t.Fatalf("manifest contacts = %#v, want %d entries", archived.Contacts, len(contacts))
	}
	if archived.Contacts[1].Name != "WhatsApp" || archived.Contacts[2].Value != "example@mail.com" {
		t.Fatalf("manifest contacts order = %#v", archived.Contacts)
	}
	if !archived.Contacts[0].ShowQR || archived.Contacts[1].ShowQR || !archived.Contacts[2].ShowQR {
		t.Fatalf("manifest contact QR switches = %#v", archived.Contacts)
	}
	if archived.Contacts[0].OrderNotice || !archived.Contacts[1].OrderNotice ||
		archived.Contacts[2].OrderNotice {
		t.Fatalf("manifest contact order notice flags = %#v", archived.Contacts)
	}

	// Replace the live list before restoring the archive.
	saveTestContacts(t, env.db, []settings.Contact{{Name: "Телефон", Value: "+10000000000"}})

	summary := validateArchive(t, env.service, archive)
	backupSummary, err := env.service.PrepareBackup()
	if err != nil {
		t.Fatalf("prepare safety backup: %v", err)
	}
	var safety bytes.Buffer
	if err := env.service.WriteArchive(context.Background(), backupSummary.ID, &safety); err != nil {
		t.Fatalf("write safety backup: %v", err)
	}
	if _, err := env.service.ConfirmBackup(backupSummary.ID); err != nil {
		t.Fatalf("confirm safety backup: %v", err)
	}
	if _, err := env.service.ApplyRestore(
		context.Background(), summary.ID, "ЗАМЕНИТЬ ДАННЫЕ", backupSummary.ID,
	); err != nil {
		t.Fatalf("apply restore: %v", err)
	}

	restored := readTestContacts(t, env.db)
	if len(restored) != len(contacts) {
		t.Fatalf("restored contacts = %#v, want %d entries", restored, len(contacts))
	}
	for index := range contacts {
		if restored[index] != contacts[index] {
			t.Fatalf("restored contact %d = %#v, want %#v", index, restored[index], contacts[index])
		}
	}
}

func TestRestoreContactsFromOldArchiveWithoutShowQR(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	saveTestContacts(t, env.db, []settings.Contact{
		{Name: "Instagram", Value: "https://instagram.com/example", ShowQR: true},
	})

	archive := buildArchive(t, env.service)

	// Simulate an archive created before show_qr existed by removing the field
	// from the raw manifest. Every archived contact must still restore.
	var raw map[string]any
	if err := json.Unmarshal(readArchiveEntry(t, archive, "manifest.json"), &raw); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	contactList, ok := raw["contacts"].([]any)
	if !ok || len(contactList) != 1 {
		t.Fatalf("manifest contacts = %#v, want one entry", raw["contacts"])
	}
	for _, entry := range contactList {
		contact, ok := entry.(map[string]any)
		if !ok {
			t.Fatalf("manifest contact = %#v, want object", entry)
		}
		delete(contact, "show_qr")
	}
	manifestData, err := json.Marshal(raw)
	if err != nil {
		t.Fatalf("encode old manifest: %v", err)
	}
	archive = rewriteZip(t, archive, map[string][]byte{"manifest.json": manifestData}, nil)

	// Replace the live list so the restore result is observable.
	saveTestContacts(t, env.db, []settings.Contact{
		{Name: "Телефон", Value: "+10000000000", ShowQR: true},
	})

	summary := validateArchive(t, env.service, archive)
	backupSummary, err := env.service.PrepareBackup()
	if err != nil {
		t.Fatalf("prepare safety backup: %v", err)
	}
	var safety bytes.Buffer
	if err := env.service.WriteArchive(context.Background(), backupSummary.ID, &safety); err != nil {
		t.Fatalf("write safety backup: %v", err)
	}
	if _, err := env.service.ConfirmBackup(backupSummary.ID); err != nil {
		t.Fatalf("confirm safety backup: %v", err)
	}
	if _, err := env.service.ApplyRestore(
		context.Background(), summary.ID, "ЗАМЕНИТЬ ДАННЫЕ", backupSummary.ID,
	); err != nil {
		t.Fatalf("apply old restore: %v", err)
	}

	restored := readTestContacts(t, env.db)
	if len(restored) != 1 || restored[0].Name != "Instagram" {
		t.Fatalf("restored contacts = %#v, want archived Instagram contact", restored)
	}
	if restored[0].ShowQR {
		t.Fatalf("old archive show_qr = true, want false")
	}
}

func TestRestoreOldArchiveWithoutContactsKeepsCurrentContacts(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	archive := buildArchive(t, env.service)

	// Simulate an archive created before contacts existed.
	var manifestValue manifest
	if err := json.Unmarshal(readArchiveEntry(t, archive, "manifest.json"), &manifestValue); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	manifestValue.Contacts = nil
	manifestData, err := json.Marshal(manifestValue)
	if err != nil {
		t.Fatalf("encode old manifest: %v", err)
	}
	archive = rewriteZip(t, archive, map[string][]byte{"manifest.json": manifestData}, nil)

	current := []settings.Contact{{Name: "Телефон", Value: "+5491112345678"}}
	saveTestContacts(t, env.db, current)

	summary := validateArchive(t, env.service, archive)
	backupSummary, err := env.service.PrepareBackup()
	if err != nil {
		t.Fatalf("prepare safety backup: %v", err)
	}
	var safety bytes.Buffer
	if err := env.service.WriteArchive(context.Background(), backupSummary.ID, &safety); err != nil {
		t.Fatalf("write safety backup: %v", err)
	}
	if _, err := env.service.ConfirmBackup(backupSummary.ID); err != nil {
		t.Fatalf("confirm safety backup: %v", err)
	}
	if _, err := env.service.ApplyRestore(
		context.Background(), summary.ID, "ЗАМЕНИТЬ ДАННЫЕ", backupSummary.ID,
	); err != nil {
		t.Fatalf("apply old restore: %v", err)
	}

	restored := readTestContacts(t, env.db)
	if len(restored) != 1 || restored[0] != current[0] {
		t.Fatalf("old archive changed contacts to %#v, want %#v", restored, current)
	}
}

func TestBackupAndRestorePreservesDishesWithoutPrice(t *testing.T) {
	env := newTestEnv(t, 0)
	dishID := seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	if _, err := env.db.Exec(`UPDATE dishes SET price = NULL WHERE id = ?`, dishID); err != nil {
		t.Fatalf("clear dish price: %v", err)
	}
	if _, err := env.db.Exec(`UPDATE order_items SET unit_price = NULL`); err != nil {
		t.Fatalf("clear order item price: %v", err)
	}

	archive := buildArchive(t, env.service)

	// Change the live values so a successful restore is observable.
	if _, err := env.db.Exec(`UPDATE dishes SET price = 999 WHERE id = ?`, dishID); err != nil {
		t.Fatalf("set live dish price: %v", err)
	}
	if _, err := env.db.Exec(`UPDATE order_items SET unit_price = 999`); err != nil {
		t.Fatalf("set live order item price: %v", err)
	}

	summary := validateArchive(t, env.service, archive)
	backupSummary, err := env.service.PrepareBackup()
	if err != nil {
		t.Fatalf("prepare safety backup: %v", err)
	}
	var safety bytes.Buffer
	if err := env.service.WriteArchive(context.Background(), backupSummary.ID, &safety); err != nil {
		t.Fatalf("write safety backup: %v", err)
	}
	if _, err := env.service.ConfirmBackup(backupSummary.ID); err != nil {
		t.Fatalf("confirm safety backup: %v", err)
	}
	if _, err := env.service.ApplyRestore(
		context.Background(), summary.ID, "ЗАМЕНИТЬ ДАННЫЕ", backupSummary.ID,
	); err != nil {
		t.Fatalf("apply restore: %v", err)
	}

	var dishPrice, itemPrice sql.NullInt64
	if err := env.db.QueryRow(`SELECT price FROM dishes WHERE id = ?`, dishID).Scan(&dishPrice); err != nil {
		t.Fatalf("read restored dish price: %v", err)
	}
	if dishPrice.Valid {
		t.Fatalf("restored dish price = %d, want NULL", dishPrice.Int64)
	}
	if err := env.db.QueryRow(`SELECT unit_price FROM order_items`).Scan(&itemPrice); err != nil {
		t.Fatalf("read restored order item price: %v", err)
	}
	if itemPrice.Valid {
		t.Fatalf("restored order item price = %d, want NULL", itemPrice.Int64)
	}
}

func TestRestoreArchiveWithLegacyNotNullPriceColumns(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	archive := buildArchive(t, env.service)

	// Rebuild the archived database with the pre-feature NOT NULL constraints.
	// This is what an archive created by the previous app version contains.
	oldDBPath := filepath.Join(t.TempDir(), "legacy-price.db")
	if err := os.WriteFile(oldDBPath, readArchiveEntry(t, archive, "database/orders.db"), 0o600); err != nil {
		t.Fatalf("write archived database: %v", err)
	}
	oldDB, err := openSQLite(oldDBPath, true)
	if err != nil {
		t.Fatalf("open archived database: %v", err)
	}

	ctx := context.Background()
	conn, err := oldDB.Conn(ctx)
	if err != nil {
		oldDB.Close()
		t.Fatalf("get archived database connection: %v", err)
	}
	if _, err := conn.ExecContext(ctx, `PRAGMA foreign_keys = OFF`); err != nil {
		conn.Close()
		oldDB.Close()
		t.Fatalf("disable archived foreign keys: %v", err)
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		conn.Close()
		oldDB.Close()
		t.Fatalf("begin archived schema rebuild: %v", err)
	}
	if _, err := tx.ExecContext(ctx, `
		CREATE TABLE dishes_legacy_price (
			id INTEGER PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT NOT NULL,
			weight_grams INTEGER CHECK(weight_grams > 0),
			price INTEGER NOT NULL CHECK(price >= 0),
			is_available INTEGER NOT NULL DEFAULT 1,
			menu_type TEXT NOT NULL DEFAULT 'home'
				CHECK(menu_type IN ('home', 'banquet', 'both', 'hidden')),
			previous_menu_type TEXT NOT NULL DEFAULT '',
			emoji TEXT NOT NULL DEFAULT '🍽️',
			photo_url TEXT NOT NULL DEFAULT ''
		);
		INSERT INTO dishes_legacy_price
			SELECT id, name, description, weight_grams, price, is_available,
			       menu_type, previous_menu_type, emoji, photo_url
			FROM dishes;
		DROP TABLE dishes;
		ALTER TABLE dishes_legacy_price RENAME TO dishes;
	`); err != nil {
		tx.Rollback()
		conn.Close()
		oldDB.Close()
		t.Fatalf("rebuild archived dishes: %v", err)
	}
	if _, err := tx.ExecContext(ctx, `
		CREATE TABLE order_items_legacy_price (
			id INTEGER PRIMARY KEY,
			order_id INTEGER NOT NULL,
			dish_id INTEGER,
			dish_name TEXT NOT NULL,
			weight_grams INTEGER,
			quantity REAL NOT NULL CHECK(quantity > 0),
			unit_price INTEGER NOT NULL CHECK(unit_price >= 0),
			FOREIGN KEY (order_id) REFERENCES orders(id),
			FOREIGN KEY (dish_id) REFERENCES dishes(id)
		);
		INSERT INTO order_items_legacy_price
			SELECT id, order_id, dish_id, dish_name, weight_grams, quantity, unit_price
			FROM order_items;
		DROP TABLE order_items;
		ALTER TABLE order_items_legacy_price RENAME TO order_items;
		CREATE INDEX idx_order_items_order_id ON order_items(order_id);

		CREATE TABLE orders_legacy_buyer (
			id INTEGER PRIMARY KEY,
			token_hash TEXT NOT NULL UNIQUE,
			token TEXT NOT NULL DEFAULT '',
			customer_name TEXT NOT NULL DEFAULT '',
			customer_phone TEXT NOT NULL DEFAULT '',
			comment TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			show_prices INTEGER NOT NULL DEFAULT 1 CHECK (show_prices IN (0, 1)),
			currency TEXT NOT NULL DEFAULT 'RUB',
			total INTEGER CHECK(total >= 0)
		);
		INSERT INTO orders_legacy_buyer (
			id, token_hash, token, customer_name, customer_phone, comment,
			created_at, show_prices, currency, total
		)
		SELECT
			id, token_hash, token, customer_name, customer_phone, comment,
			created_at, show_prices, currency, total
		FROM orders;
		DROP TABLE orders;
		ALTER TABLE orders_legacy_buyer RENAME TO orders;
		CREATE INDEX idx_orders_customer_phone ON orders(customer_phone);
		CREATE INDEX idx_orders_created_at ON orders(created_at);
	`); err != nil {
		tx.Rollback()
		conn.Close()
		oldDB.Close()
		t.Fatalf("rebuild archived order items: %v", err)
	}
	if err := tx.Commit(); err != nil {
		conn.Close()
		oldDB.Close()
		t.Fatalf("commit archived schema rebuild: %v", err)
	}
	if _, err := conn.ExecContext(ctx, `PRAGMA foreign_keys = ON`); err != nil {
		conn.Close()
		oldDB.Close()
		t.Fatalf("enable archived foreign keys: %v", err)
	}
	fingerprint, err := schemaFingerprint(ctx, oldDB)
	conn.Close()
	if err != nil {
		oldDB.Close()
		t.Fatalf("fingerprint legacy archive: %v", err)
	}
	if err := oldDB.Close(); err != nil {
		t.Fatalf("close legacy archive: %v", err)
	}

	oldDBData, err := os.ReadFile(oldDBPath)
	if err != nil {
		t.Fatalf("read rebuilt archive database: %v", err)
	}
	oldDBInfo, err := fileInfo(oldDBPath)
	if err != nil {
		t.Fatalf("stat rebuilt archive database: %v", err)
	}

	var manifestValue manifest
	if err := json.Unmarshal(readArchiveEntry(t, archive, "manifest.json"), &manifestValue); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	manifestValue.SchemaFingerprint = fingerprint
	manifestValue.Database.Size = oldDBInfo.Size()
	manifestValue.Database.SHA256 = oldDBInfo.hash
	manifestData, err := json.Marshal(manifestValue)
	if err != nil {
		t.Fatalf("encode legacy manifest: %v", err)
	}
	archive = rewriteZip(t, archive, map[string][]byte{
		"manifest.json":      manifestData,
		"database/orders.db": oldDBData,
	}, nil)

	summary := validateArchive(t, env.service, archive)
	backupSummary, err := env.service.PrepareBackup()
	if err != nil {
		t.Fatalf("prepare safety backup: %v", err)
	}
	var safety bytes.Buffer
	if err := env.service.WriteArchive(context.Background(), backupSummary.ID, &safety); err != nil {
		t.Fatalf("write safety backup: %v", err)
	}
	if _, err := env.service.ConfirmBackup(backupSummary.ID); err != nil {
		t.Fatalf("confirm safety backup: %v", err)
	}
	if _, err := env.service.ApplyRestore(
		context.Background(), summary.ID, "ЗАМЕНИТЬ ДАННЫЕ", backupSummary.ID,
	); err != nil {
		t.Fatalf("apply legacy archive: %v", err)
	}

	var dishPrice int64
	if err := env.db.QueryRow(`SELECT price FROM dishes`).Scan(&dishPrice); err != nil {
		t.Fatalf("read restored dish price: %v", err)
	}
	if dishPrice != 300 {
		t.Fatalf("restored dish price = %d, want 300", dishPrice)
	}

	var legacyBuyer string
	if err := env.db.QueryRow(`SELECT buyer FROM orders LIMIT 1`).Scan(&legacyBuyer); err != nil {
		t.Fatalf("read restored legacy buyer: %v", err)
	}
	if legacyBuyer != "" {
		t.Fatalf("restored legacy buyer = %q, want an empty value", legacyBuyer)
	}
}

func heroCopyText(value string) *string {
	return &value
}

func saveTestHeroCopy(t *testing.T, db *sql.DB, overrides settings.HeroCopyOverrides) {
	t.Helper()

	encoded, err := settings.MarshalHeroCopyOverrides(overrides)
	if err != nil {
		t.Fatalf("encode hero copy: %v", err)
	}
	if _, err := db.Exec(
		`UPDATE site_settings SET hero_copy_json = ? WHERE id = 1`,
		encoded,
	); err != nil {
		t.Fatalf("save hero copy: %v", err)
	}
}

func readTestHeroCopy(t *testing.T, db *sql.DB) settings.HeroCopyOverrides {
	t.Helper()

	var raw string
	if err := db.QueryRow(
		`SELECT hero_copy_json FROM site_settings WHERE id = 1`,
	).Scan(&raw); err != nil {
		t.Fatalf("read hero copy: %v", err)
	}
	return settings.ParseHeroCopyOverrides(raw)
}

func TestBackupAndRestoreIncludesHeroCopyOverrides(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	overrides := settings.HeroCopyOverrides{
		Eyebrow:     heroCopyText(""),
		Title:       heroCopyText("Домашние блюда,"),
		TitleAccent: heroCopyText("как у бабушки"),
		Lead:        heroCopyText("Новый приветственный текст."),
		Point1:      heroCopyText("Свои рецепты"),
		BadgeLabel:  heroCopyText("Сегодня"),
		BadgeText:   heroCopyText("Печём с утра"),
	}
	saveTestHeroCopy(t, env.db, overrides)

	archive := buildArchive(t, env.service)

	var archived manifest
	if err := json.Unmarshal(readArchiveEntry(t, archive, "manifest.json"), &archived); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	if archived.HeroCopy == nil || !reflect.DeepEqual(*archived.HeroCopy, overrides) {
		t.Fatalf("manifest hero copy = %#v, want %#v", archived.HeroCopy, overrides)
	}
	if archived.HeroCopy.Eyebrow == nil || *archived.HeroCopy.Eyebrow != "" {
		t.Fatalf("manifest should keep the explicitly hidden eyebrow: %#v", archived.HeroCopy)
	}
	if archived.HeroCopy.Point2 != nil {
		t.Fatalf("manifest should omit fields without overrides: %#v", archived.HeroCopy)
	}

	// Replace the live overrides before restoring the archive.
	saveTestHeroCopy(t, env.db, settings.HeroCopyOverrides{
		Eyebrow: heroCopyText("Текущая подпись"),
		Point3:  heroCopyText("Текущее преимущество"),
	})

	summary := validateArchive(t, env.service, archive)
	backupSummary, err := env.service.PrepareBackup()
	if err != nil {
		t.Fatalf("prepare safety backup: %v", err)
	}
	var safety bytes.Buffer
	if err := env.service.WriteArchive(context.Background(), backupSummary.ID, &safety); err != nil {
		t.Fatalf("write safety backup: %v", err)
	}
	if _, err := env.service.ConfirmBackup(backupSummary.ID); err != nil {
		t.Fatalf("confirm safety backup: %v", err)
	}
	if _, err := env.service.ApplyRestore(
		context.Background(), summary.ID, "ЗАМЕНИТЬ ДАННЫЕ", backupSummary.ID,
	); err != nil {
		t.Fatalf("apply restore: %v", err)
	}

	restored := readTestHeroCopy(t, env.db)
	if !reflect.DeepEqual(restored, overrides) {
		t.Fatalf("restored hero copy = %#v, want %#v", restored, overrides)
	}

	// The effective value combines archived overrides with code defaults. The
	// explicitly empty eyebrow stays hidden, while the omitted point 2 falls
	// back to the original text.
	value := settings.ResolveHeroCopy(restored)
	if value.Eyebrow != "" {
		t.Fatalf("restored eyebrow = %q, want hidden", value.Eyebrow)
	}
	if value.Point2 != settings.DefaultHeroPoint2 {
		t.Fatalf("restored point 2 = %q, want original %q", value.Point2, settings.DefaultHeroPoint2)
	}
}

func TestRestoreOldArchiveWithoutHeroCopyUsesCodeDefaults(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	archive := buildArchive(t, env.service)

	// Simulate an archive created before the welcome block was editable.
	var manifestValue manifest
	if err := json.Unmarshal(readArchiveEntry(t, archive, "manifest.json"), &manifestValue); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	manifestValue.HeroCopy = nil
	manifestData, err := json.Marshal(manifestValue)
	if err != nil {
		t.Fatalf("encode old manifest: %v", err)
	}
	archive = rewriteZip(t, archive, map[string][]byte{"manifest.json": manifestData}, nil)

	// Even a currently customized site must return to the original texts.
	saveTestHeroCopy(t, env.db, settings.HeroCopyOverrides{
		Title:      heroCopyText("Текущий заголовок"),
		BadgeText:  heroCopyText("Текущая подпись"),
		Point1:     heroCopyText("Текущее преимущество"),
		BadgeLabel: heroCopyText("Завтра"),
	})

	summary := validateArchive(t, env.service, archive)
	backupSummary, err := env.service.PrepareBackup()
	if err != nil {
		t.Fatalf("prepare safety backup: %v", err)
	}
	var safety bytes.Buffer
	if err := env.service.WriteArchive(context.Background(), backupSummary.ID, &safety); err != nil {
		t.Fatalf("write safety backup: %v", err)
	}
	if _, err := env.service.ConfirmBackup(backupSummary.ID); err != nil {
		t.Fatalf("confirm safety backup: %v", err)
	}
	if _, err := env.service.ApplyRestore(
		context.Background(), summary.ID, "ЗАМЕНИТЬ ДАННЫЕ", backupSummary.ID,
	); err != nil {
		t.Fatalf("apply old restore: %v", err)
	}

	restored := readTestHeroCopy(t, env.db)
	if !restored.IsZero() {
		t.Fatalf("old archive left overrides %#v, want defaults", restored)
	}
	if value := settings.ResolveHeroCopy(restored); value != settings.DefaultHeroCopy {
		t.Fatalf("old archive effective copy = %#v, want %#v", value, settings.DefaultHeroCopy)
	}
}

func galleryCopyText(value string) *string {
	return &value
}

func saveTestGalleryCopy(t *testing.T, db *sql.DB, overrides settings.GalleryCopyOverrides) {
	t.Helper()

	encoded, err := settings.MarshalGalleryCopyOverrides(overrides)
	if err != nil {
		t.Fatalf("encode gallery copy: %v", err)
	}
	if _, err := db.Exec(
		`UPDATE site_settings SET gallery_copy_json = ? WHERE id = 1`,
		encoded,
	); err != nil {
		t.Fatalf("save gallery copy: %v", err)
	}
}

func readTestGalleryCopy(t *testing.T, db *sql.DB) settings.GalleryCopyOverrides {
	t.Helper()

	var raw string
	if err := db.QueryRow(
		`SELECT gallery_copy_json FROM site_settings WHERE id = 1`,
	).Scan(&raw); err != nil {
		t.Fatalf("read gallery copy: %v", err)
	}
	return settings.ParseGalleryCopyOverrides(raw)
}

func TestBackupAndRestoreIncludesGalleryCopyOverrides(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	overrides := settings.GalleryCopyOverrides{
		Eyebrow:     galleryCopyText(""),
		Title:       galleryCopyText("Наши праздники"),
		TitleAccent: galleryCopyText("в деталях"),
		Lead:        galleryCopyText("Новый текст галереи."),
	}
	saveTestGalleryCopy(t, env.db, overrides)

	archive := buildArchive(t, env.service)

	var archived manifest
	if err := json.Unmarshal(readArchiveEntry(t, archive, "manifest.json"), &archived); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	if archived.GalleryCopy == nil || !reflect.DeepEqual(*archived.GalleryCopy, overrides) {
		t.Fatalf("manifest gallery copy = %#v, want %#v", archived.GalleryCopy, overrides)
	}
	if archived.GalleryCopy.Eyebrow == nil || *archived.GalleryCopy.Eyebrow != "" {
		t.Fatalf("manifest should keep the explicitly hidden eyebrow: %#v", archived.GalleryCopy)
	}

	// Replace the live overrides before restoring the archive.
	saveTestGalleryCopy(t, env.db, settings.GalleryCopyOverrides{
		Title: galleryCopyText("Текущий заголовок"),
		Lead:  galleryCopyText("Текущее описание"),
	})

	summary := validateArchive(t, env.service, archive)
	backupSummary, err := env.service.PrepareBackup()
	if err != nil {
		t.Fatalf("prepare safety backup: %v", err)
	}
	var safety bytes.Buffer
	if err := env.service.WriteArchive(context.Background(), backupSummary.ID, &safety); err != nil {
		t.Fatalf("write safety backup: %v", err)
	}
	if _, err := env.service.ConfirmBackup(backupSummary.ID); err != nil {
		t.Fatalf("confirm safety backup: %v", err)
	}
	if _, err := env.service.ApplyRestore(
		context.Background(), summary.ID, "ЗАМЕНИТЬ ДАННЫЕ", backupSummary.ID,
	); err != nil {
		t.Fatalf("apply restore: %v", err)
	}

	restored := readTestGalleryCopy(t, env.db)
	if !reflect.DeepEqual(restored, overrides) {
		t.Fatalf("restored gallery copy = %#v, want %#v", restored, overrides)
	}

	// The effective value combines archived overrides with code defaults. The
	// explicitly empty eyebrow stays hidden, while every omitted field falls
	// back to the original text.
	value := settings.ResolveGalleryCopy(restored)
	if value.Eyebrow != "" {
		t.Fatalf("restored eyebrow = %q, want hidden", value.Eyebrow)
	}
	if value.Title != "Наши праздники" || value.TitleAccent != "в деталях" {
		t.Fatalf("restored title = %#v, want the archived values", value)
	}
}

func TestRestoreOldArchiveWithoutGalleryCopyUsesCodeDefaults(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	archive := buildArchive(t, env.service)

	// Simulate an archive created before the gallery title block was editable.
	var manifestValue manifest
	if err := json.Unmarshal(readArchiveEntry(t, archive, "manifest.json"), &manifestValue); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	manifestValue.GalleryCopy = nil
	manifestData, err := json.Marshal(manifestValue)
	if err != nil {
		t.Fatalf("encode old manifest: %v", err)
	}
	archive = rewriteZip(t, archive, map[string][]byte{"manifest.json": manifestData}, nil)

	// Even a currently customized gallery must return to the original texts.
	saveTestGalleryCopy(t, env.db, settings.GalleryCopyOverrides{
		Eyebrow:     galleryCopyText("Текущая подпись"),
		Title:       galleryCopyText("Текущий заголовок"),
		TitleAccent: galleryCopyText(""),
		Lead:        galleryCopyText("Текущее описание"),
	})

	summary := validateArchive(t, env.service, archive)
	backupSummary, err := env.service.PrepareBackup()
	if err != nil {
		t.Fatalf("prepare safety backup: %v", err)
	}
	var safety bytes.Buffer
	if err := env.service.WriteArchive(context.Background(), backupSummary.ID, &safety); err != nil {
		t.Fatalf("write safety backup: %v", err)
	}
	if _, err := env.service.ConfirmBackup(backupSummary.ID); err != nil {
		t.Fatalf("confirm safety backup: %v", err)
	}
	if _, err := env.service.ApplyRestore(
		context.Background(), summary.ID, "ЗАМЕНИТЬ ДАННЫЕ", backupSummary.ID,
	); err != nil {
		t.Fatalf("apply old restore: %v", err)
	}

	restored := readTestGalleryCopy(t, env.db)
	if !restored.IsZero() {
		t.Fatalf("old archive left overrides %#v, want defaults", restored)
	}
	if value := settings.ResolveGalleryCopy(restored); value != settings.DefaultGalleryCopy {
		t.Fatalf("old archive effective copy = %#v, want %#v", value, settings.DefaultGalleryCopy)
	}
}

func TestBackupAndRestorePreservesOrderSnapshot(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	if _, err := env.db.Exec(`
		UPDATE orders
		SET show_prices = 1, currency = 'USD', total = 600, buyer = 'company'
	`); err != nil {
		t.Fatalf("write order snapshot: %v", err)
	}
	if _, err := env.db.Exec(`
		UPDATE order_items
		SET description = 'Историческое описание', line_total = 600
	`); err != nil {
		t.Fatalf("write order item snapshot: %v", err)
	}

	archive := buildArchive(t, env.service)

	if _, err := env.db.Exec(`
		UPDATE orders
		SET show_prices = 0, currency = 'ARS', total = NULL, buyer = 'self'
	`); err != nil {
		t.Fatalf("change live order snapshot: %v", err)
	}
	if _, err := env.db.Exec(`
		UPDATE order_items
		SET description = 'Новое описание', line_total = 999
	`); err != nil {
		t.Fatalf("change live order item snapshot: %v", err)
	}

	summary := validateArchive(t, env.service, archive)
	backupSummary, err := env.service.PrepareBackup()
	if err != nil {
		t.Fatalf("prepare safety backup: %v", err)
	}
	var safety bytes.Buffer
	if err := env.service.WriteArchive(context.Background(), backupSummary.ID, &safety); err != nil {
		t.Fatalf("write safety backup: %v", err)
	}
	if _, err := env.service.ConfirmBackup(backupSummary.ID); err != nil {
		t.Fatalf("confirm safety backup: %v", err)
	}
	if _, err := env.service.ApplyRestore(
		context.Background(), summary.ID, "ЗАМЕНИТЬ ДАННЫЕ", backupSummary.ID,
	); err != nil {
		t.Fatalf("apply restore: %v", err)
	}

	var (
		showPrices  int
		currency    string
		total       sql.NullInt64
		buyer       string
		description string
		lineTotal   sql.NullInt64
	)
	if err := env.db.QueryRow(`
		SELECT show_prices, currency, total, buyer FROM orders
	`).Scan(&showPrices, &currency, &total, &buyer); err != nil {
		t.Fatalf("read restored order snapshot: %v", err)
	}
	if err := env.db.QueryRow(`
		SELECT description, line_total FROM order_items
	`).Scan(&description, &lineTotal); err != nil {
		t.Fatalf("read restored order item snapshot: %v", err)
	}

	if showPrices != 1 || currency != "USD" || !total.Valid || total.Int64 != 600 {
		t.Fatalf("restored order snapshot = show %d, currency %q, total %v", showPrices, currency, total)
	}
	if buyer != "company" {
		t.Fatalf("restored order buyer = %q, want %q", buyer, "company")
	}
	if description != "Историческое описание" || !lineTotal.Valid || lineTotal.Int64 != 600 {
		t.Fatalf("restored item snapshot = description %q, line total %v", description, lineTotal)
	}
}

func coverageCopyText(value string) *string {
	return &value
}

func saveTestCoverageCopy(t *testing.T, db *sql.DB, overrides settings.CoverageCopyOverrides) {
	t.Helper()

	encoded, err := settings.MarshalCoverageCopyOverrides(overrides)
	if err != nil {
		t.Fatalf("encode coverage copy: %v", err)
	}
	if _, err := db.Exec(
		`UPDATE site_settings SET coverage_copy_json = ? WHERE id = 1`,
		encoded,
	); err != nil {
		t.Fatalf("save coverage copy: %v", err)
	}
}

func readTestCoverageCopy(t *testing.T, db *sql.DB) settings.CoverageCopyOverrides {
	t.Helper()

	var raw string
	if err := db.QueryRow(
		`SELECT coverage_copy_json FROM site_settings WHERE id = 1`,
	).Scan(&raw); err != nil {
		t.Fatalf("read coverage copy: %v", err)
	}
	return settings.ParseCoverageCopyOverrides(raw)
}

func TestBackupAndRestoreIncludesCoverageCopyOverrides(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	overrides := settings.CoverageCopyOverrides{
		Eyebrow:     coverageCopyText(""),
		Title:       coverageCopyText("Работаем в этих районах"),
		Lead:        coverageCopyText("Новый текст страницы зон работы."),
		OutsideNote: coverageCopyText("Выезд по договорённости."),
	}
	saveTestCoverageCopy(t, env.db, overrides)

	archive := buildArchive(t, env.service)

	var archived manifest
	if err := json.Unmarshal(readArchiveEntry(t, archive, "manifest.json"), &archived); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	if archived.CoverageCopy == nil || !reflect.DeepEqual(*archived.CoverageCopy, overrides) {
		t.Fatalf("manifest coverage copy = %#v, want %#v", archived.CoverageCopy, overrides)
	}
	if archived.CoverageCopy.Eyebrow == nil || *archived.CoverageCopy.Eyebrow != "" {
		t.Fatalf("manifest should keep the explicitly hidden eyebrow: %#v", archived.CoverageCopy)
	}

	// Replace the live overrides before restoring the archive.
	saveTestCoverageCopy(t, env.db, settings.CoverageCopyOverrides{
		Title: coverageCopyText("Текущий заголовок"),
	})

	summary := validateArchive(t, env.service, archive)
	backupSummary, err := env.service.PrepareBackup()
	if err != nil {
		t.Fatalf("prepare safety backup: %v", err)
	}
	var safety bytes.Buffer
	if err := env.service.WriteArchive(context.Background(), backupSummary.ID, &safety); err != nil {
		t.Fatalf("write safety backup: %v", err)
	}
	if _, err := env.service.ConfirmBackup(backupSummary.ID); err != nil {
		t.Fatalf("confirm safety backup: %v", err)
	}
	if _, err := env.service.ApplyRestore(
		context.Background(), summary.ID, "ЗАМЕНИТЬ ДАННЫЕ", backupSummary.ID,
	); err != nil {
		t.Fatalf("apply restore: %v", err)
	}

	restored := readTestCoverageCopy(t, env.db)
	if !reflect.DeepEqual(restored, overrides) {
		t.Fatalf("restored coverage copy = %#v, want %#v", restored, overrides)
	}

	value := settings.ResolveCoverageCopy(restored)
	if value.Eyebrow != "" {
		t.Fatalf("restored eyebrow = %q, want hidden", value.Eyebrow)
	}
	if value.Title != "Работаем в этих районах" || value.Lead != "Новый текст страницы зон работы." {
		t.Fatalf("restored coverage copy = %#v, want the archived values", value)
	}
}

func TestRestoreOldArchiveWithoutCoverageCopyUsesCodeDefaults(t *testing.T) {
	env := newTestEnv(t, 0)
	seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	archive := buildArchive(t, env.service)

	// Simulate an archive created before the coverage heading was editable.
	var manifestValue manifest
	if err := json.Unmarshal(readArchiveEntry(t, archive, "manifest.json"), &manifestValue); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	manifestValue.CoverageCopy = nil
	manifestData, err := json.Marshal(manifestValue)
	if err != nil {
		t.Fatalf("encode old manifest: %v", err)
	}
	archive = rewriteZip(t, archive, map[string][]byte{"manifest.json": manifestData}, nil)

	saveTestCoverageCopy(t, env.db, settings.CoverageCopyOverrides{
		Title: coverageCopyText("Текущий заголовок"),
	})

	summary := validateArchive(t, env.service, archive)
	backupSummary, err := env.service.PrepareBackup()
	if err != nil {
		t.Fatalf("prepare safety backup: %v", err)
	}
	var safety bytes.Buffer
	if err := env.service.WriteArchive(context.Background(), backupSummary.ID, &safety); err != nil {
		t.Fatalf("write safety backup: %v", err)
	}
	if _, err := env.service.ConfirmBackup(backupSummary.ID); err != nil {
		t.Fatalf("confirm safety backup: %v", err)
	}
	if _, err := env.service.ApplyRestore(
		context.Background(), summary.ID, "ЗАМЕНИТЬ ДАННЫЕ", backupSummary.ID,
	); err != nil {
		t.Fatalf("apply old restore: %v", err)
	}

	restored := readTestCoverageCopy(t, env.db)
	if !restored.IsZero() {
		t.Fatalf("old archive left overrides %#v, want defaults", restored)
	}
	if value := settings.ResolveCoverageCopy(restored); value != settings.DefaultCoverageCopy {
		t.Fatalf("old archive effective copy = %#v, want %#v", value, settings.DefaultCoverageCopy)
	}
}

func TestBackupAndRestoreIncludesCustomDishes(t *testing.T) {
	env := newTestEnv(t, 0)
	orderID := seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	var ingredientID int64
	if err := env.db.QueryRow(
		`SELECT id FROM ingredients WHERE name = 'Свёкла'`,
	).Scan(&ingredientID); err != nil {
		t.Fatalf("read ingredient ID: %v", err)
	}

	customDishResult, err := env.db.Exec(
		`INSERT INTO order_custom_dishes (order_id, name, description, quantity)
		 VALUES (?, 'Плов', 'Без острого', 2)`,
		orderID,
	)
	if err != nil {
		t.Fatalf("insert custom dish: %v", err)
	}
	customDishID, _ := customDishResult.LastInsertId()
	if _, err := env.db.Exec(
		`INSERT INTO order_custom_dish_ingredients (
			custom_dish_id, ingredient_id, ingredient_name, quantity_text
		) VALUES (?, ?, 'Свёкла', '300 г'), (?, NULL, 'Шафран', 'по вкусу')`,
		customDishID, ingredientID, customDishID,
	); err != nil {
		t.Fatalf("insert custom dish ingredients: %v", err)
	}

	archive := buildArchive(t, env.service)

	var archived manifest
	if err := json.Unmarshal(readArchiveEntry(t, archive, "manifest.json"), &archived); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	if archived.Counts["order_custom_dishes"] != 1 {
		t.Fatalf("custom dish count = %d, want 1", archived.Counts["order_custom_dishes"])
	}
	if archived.Counts["order_custom_dish_ingredients"] != 2 {
		t.Fatalf("custom ingredient count = %d, want 2", archived.Counts["order_custom_dish_ingredients"])
	}

	// Change and add live rows before restoring the archive.
	if _, err := env.db.Exec(`UPDATE order_custom_dishes SET name = 'Изменено'`); err != nil {
		t.Fatalf("change custom dish: %v", err)
	}
	if _, err := env.db.Exec(
		`INSERT INTO order_custom_dishes (order_id, name, quantity)
		 VALUES (?, 'Лишнее', 1)`,
		orderID,
	); err != nil {
		t.Fatalf("insert extra custom dish: %v", err)
	}

	summary := validateArchive(t, env.service, archive)
	backupSummary, err := env.service.PrepareBackup()
	if err != nil {
		t.Fatalf("prepare safety backup: %v", err)
	}
	var safety bytes.Buffer
	if err := env.service.WriteArchive(context.Background(), backupSummary.ID, &safety); err != nil {
		t.Fatalf("write safety backup: %v", err)
	}
	if _, err := env.service.ConfirmBackup(backupSummary.ID); err != nil {
		t.Fatalf("confirm safety backup: %v", err)
	}
	if _, err := env.service.ApplyRestore(
		context.Background(), summary.ID, "ЗАМЕНИТЬ ДАННЫЕ", backupSummary.ID,
	); err != nil {
		t.Fatalf("apply restore: %v", err)
	}

	var name, quantityText string
	var restoredIngredientID sql.NullInt64
	if err := env.db.QueryRow(
		`SELECT name FROM order_custom_dishes`,
	).Scan(&name); err != nil {
		t.Fatalf("read restored custom dish: %v", err)
	}
	if name != "Плов" {
		t.Fatalf("restored custom dish name = %q, want Плов", name)
	}
	var count int
	if err := env.db.QueryRow(`SELECT COUNT(*) FROM order_custom_dishes`).Scan(&count); err != nil {
		t.Fatalf("count custom dishes: %v", err)
	}
	if count != 1 {
		t.Fatalf("restored custom dish count = %d, want 1", count)
	}
	if err := env.db.QueryRow(
		`SELECT ingredient_id, quantity_text
		 FROM order_custom_dish_ingredients
		 WHERE ingredient_name = 'Свёкла'`,
	).Scan(&restoredIngredientID, &quantityText); err != nil {
		t.Fatalf("read restored custom ingredient: %v", err)
	}
	if !restoredIngredientID.Valid || restoredIngredientID.Int64 != ingredientID || quantityText != "300 г" {
		t.Fatalf("restored custom ingredient = %v/%q", restoredIngredientID, quantityText)
	}
}

func TestRestoreOldArchiveWithoutCustomDishesClearsCustomTables(t *testing.T) {
	env := newTestEnv(t, 0)
	orderID := seedData(t, env, "photo.jpg")
	writePhoto(t, env.uploadDir, "photo.jpg", []byte("jpeg-data"))

	archive := buildArchive(t, env.service)

	oldDBPath := filepath.Join(t.TempDir(), "old-custom.db")
	if err := os.WriteFile(oldDBPath, readArchiveEntry(t, archive, "database/orders.db"), 0o600); err != nil {
		t.Fatalf("write old database: %v", err)
	}
	oldDB, err := openSQLite(oldDBPath, true)
	if err != nil {
		t.Fatalf("open old database: %v", err)
	}
	if _, err := oldDB.Exec(`
		DROP TABLE order_custom_dish_ingredients;
		DROP TABLE order_custom_dishes;
	`); err != nil {
		oldDB.Close()
		t.Fatalf("drop custom tables: %v", err)
	}
	fingerprint, err := schemaFingerprint(context.Background(), oldDB)
	if err != nil {
		oldDB.Close()
		t.Fatalf("fingerprint old database: %v", err)
	}
	if err := oldDB.Close(); err != nil {
		t.Fatalf("close old database: %v", err)
	}

	oldDBData, err := os.ReadFile(oldDBPath)
	if err != nil {
		t.Fatalf("read old database: %v", err)
	}
	oldDBInfo, err := fileInfo(oldDBPath)
	if err != nil {
		t.Fatalf("stat old database: %v", err)
	}

	var manifestValue manifest
	if err := json.Unmarshal(readArchiveEntry(t, archive, "manifest.json"), &manifestValue); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	manifestValue.SchemaFingerprint = fingerprint
	manifestValue.Database.Size = oldDBInfo.Size()
	manifestValue.Database.SHA256 = oldDBInfo.hash
	delete(manifestValue.Counts, "order_custom_dishes")
	delete(manifestValue.Counts, "order_custom_dish_ingredients")
	manifestData, err := json.Marshal(manifestValue)
	if err != nil {
		t.Fatalf("encode old manifest: %v", err)
	}
	archive = rewriteZip(t, archive, map[string][]byte{
		"manifest.json":      manifestData,
		"database/orders.db": oldDBData,
	}, nil)

	// The live installation has custom rows that must be cleared by the old
	// archive, which knows nothing about this feature.
	if _, err := env.db.Exec(
		`INSERT INTO order_custom_dishes (order_id, name, quantity)
		 VALUES (?, 'Текущее блюдо', 1)`,
		orderID,
	); err != nil {
		t.Fatalf("insert current custom dish: %v", err)
	}

	summary := validateArchive(t, env.service, archive)
	backupSummary, err := env.service.PrepareBackup()
	if err != nil {
		t.Fatalf("prepare safety backup: %v", err)
	}
	var safety bytes.Buffer
	if err := env.service.WriteArchive(context.Background(), backupSummary.ID, &safety); err != nil {
		t.Fatalf("write safety backup: %v", err)
	}
	if _, err := env.service.ConfirmBackup(backupSummary.ID); err != nil {
		t.Fatalf("confirm safety backup: %v", err)
	}
	if _, err := env.service.ApplyRestore(
		context.Background(), summary.ID, "ЗАМЕНИТЬ ДАННЫЕ", backupSummary.ID,
	); err != nil {
		t.Fatalf("apply old restore: %v", err)
	}

	var count int
	if err := env.db.QueryRow(`SELECT COUNT(*) FROM order_custom_dishes`).Scan(&count); err != nil {
		t.Fatalf("count custom dishes after old restore: %v", err)
	}
	if count != 0 {
		t.Fatalf("old archive left %d custom dishes, want 0", count)
	}
}
