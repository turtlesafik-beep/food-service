package database

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

// TestInitSchemaMigratesLegacyPriceColumns keeps databases created before a
// dish price could be absent restorable. The migration must copy every amount
// unchanged and allow NULL only afterwards.
func TestInitSchemaMigratesLegacyPriceColumns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatalf("open legacy database: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	if _, err := db.Exec(`
		CREATE TABLE dishes (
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

		CREATE TABLE orders (
			id INTEGER PRIMARY KEY,
			token_hash TEXT NOT NULL UNIQUE,
			token TEXT NOT NULL DEFAULT '',
			customer_name TEXT NOT NULL DEFAULT '',
			customer_phone TEXT NOT NULL DEFAULT '',
			comment TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		);

		CREATE TABLE order_items (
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

		CREATE TABLE categories (
			id INTEGER PRIMARY KEY,
			name TEXT NOT NULL,
			name_key TEXT NOT NULL,
			menu_type TEXT NOT NULL CHECK(menu_type IN ('home', 'banquet')),
			UNIQUE(menu_type, name_key)
		);

		CREATE TABLE dish_categories (
			id INTEGER PRIMARY KEY,
			dish_id INTEGER NOT NULL,
			category_id INTEGER NOT NULL,
			FOREIGN KEY (dish_id) REFERENCES dishes(id) ON DELETE CASCADE,
			FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE CASCADE,
			UNIQUE(dish_id, category_id)
		);

		CREATE TABLE order_ingredients (
			id INTEGER PRIMARY KEY,
			order_item_id INTEGER NOT NULL,
			ingredient_name TEXT NOT NULL,
			unit TEXT NOT NULL,
			quantity REAL NOT NULL CHECK(quantity > 0),
			FOREIGN KEY (order_item_id) REFERENCES order_items(id)
		);

		INSERT INTO dishes (id, name, description, price)
		VALUES (1, 'Борщ', 'Старое блюдо', 250);

		INSERT INTO orders (id, token_hash, token, customer_name, customer_phone)
		VALUES (1, 'hash', 'token', 'Иван', '+70000000000');

		INSERT INTO order_items (id, order_id, dish_id, dish_name, quantity, unit_price)
		VALUES (1, 1, 1, 'Борщ', 2, 250);

		INSERT INTO categories (id, name, name_key, menu_type)
		VALUES (1, 'Супы', 'супы', 'home');

		INSERT INTO dish_categories (dish_id, category_id) VALUES (1, 1);

		INSERT INTO order_ingredients (order_item_id, ingredient_name, unit, quantity)
		VALUES (1, 'Свёкла', 'g', 200);
	`); err != nil {
		t.Fatalf("create legacy schema: %v", err)
	}

	if err := InitSchema(db); err != nil {
		t.Fatalf("migrate legacy schema: %v", err)
	}

	if notNull, err := columnIsNotNull(db, "dishes", "price"); err != nil {
		t.Fatalf("inspect dishes.price: %v", err)
	} else if notNull {
		t.Fatal("dishes.price is still NOT NULL")
	}
	if notNull, err := columnIsNotNull(db, "order_items", "unit_price"); err != nil {
		t.Fatalf("inspect order_items.unit_price: %v", err)
	} else if notNull {
		t.Fatal("order_items.unit_price is still NOT NULL")
	}

	var dishPrice int64
	if err := db.QueryRow(`SELECT price FROM dishes WHERE id = 1`).Scan(&dishPrice); err != nil {
		t.Fatalf("read migrated dish price: %v", err)
	}
	if dishPrice != 250 {
		t.Fatalf("migrated dish price = %d, want 250", dishPrice)
	}

	var itemPrice int64
	if err := db.QueryRow(`SELECT unit_price FROM order_items WHERE id = 1`).Scan(&itemPrice); err != nil {
		t.Fatalf("read migrated order item price: %v", err)
	}
	if itemPrice != 250 {
		t.Fatalf("migrated order item price = %d, want 250", itemPrice)
	}

	var legacyBuyer string
	if err := db.QueryRow(`SELECT buyer FROM orders WHERE id = 1`).Scan(&legacyBuyer); err != nil {
		t.Fatalf("read migrated order buyer: %v", err)
	}
	if legacyBuyer != "" {
		t.Fatalf("migrated legacy buyer = %q, want an empty value", legacyBuyer)
	}

	for _, check := range []struct {
		table string
		want  int
	}{
		{"dish_categories", 1},
		{"order_ingredients", 1},
	} {
		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM ` + check.table).Scan(&count); err != nil {
			t.Fatalf("count %s: %v", check.table, err)
		}
		if count != check.want {
			t.Fatalf("%s rows = %d, want %d", check.table, count, check.want)
		}
	}

	if _, err := db.Exec(
		`INSERT INTO dishes (name, description, price) VALUES ('Без цены', 'Описание', NULL)`,
	); err != nil {
		t.Fatalf("insert dish without price: %v", err)
	}
	if _, err := db.Exec(
		`INSERT INTO order_items (order_id, dish_name, quantity, unit_price)
		 VALUES (1, 'Без цены', 1, NULL)`,
	); err != nil {
		t.Fatalf("insert order item without price: %v", err)
	}

	var violations int
	if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_foreign_key_check`).Scan(&violations); err != nil {
		t.Fatalf("check foreign keys: %v", err)
	}
	if violations != 0 {
		t.Fatalf("foreign key violations after migration: %d", violations)
	}
}

// TestInitSchemaAddsVideoColumnsToExistingGallery keeps old gallery rows
// readable as photographs after video support is added.
func TestInitSchemaAddsVideoColumnsToExistingGallery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy-gallery.db")
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatalf("open legacy database: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	if _, err := db.Exec(`
		CREATE TABLE gallery_photos (
			id INTEGER PRIMARY KEY,
			filename TEXT NOT NULL UNIQUE,
			description TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			sort_order INTEGER NOT NULL DEFAULT 0
		);
		INSERT INTO gallery_photos (filename, description, sort_order)
		VALUES ('event.jpg', 'Старое фото', -1);
	`); err != nil {
		t.Fatalf("create legacy gallery: %v", err)
	}

	if err := InitSchema(db); err != nil {
		t.Fatalf("migrate legacy gallery: %v", err)
	}

	var kind, videoFilename, description string
	if err := db.QueryRow(`
		SELECT kind, video_filename, description
		FROM gallery_photos
		WHERE filename = 'event.jpg'
	`).Scan(&kind, &videoFilename, &description); err != nil {
		t.Fatalf("read migrated gallery: %v", err)
	}
	if kind != "photo" || videoFilename != "" || description != "Старое фото" {
		t.Fatalf("migrated row = kind %q, video %q, description %q", kind, videoFilename, description)
	}
}

// TestInitSchemaAddsGalleryCopyColumnToExistingSettings keeps installations
// created before the gallery title block was editable working: the new column
// is added with an empty default, while every existing setting is preserved.
func TestInitSchemaAddsGalleryCopyColumnToExistingSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy-settings.db")
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatalf("open legacy database: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	if _, err := db.Exec(`
		CREATE TABLE site_settings (
			id INTEGER PRIMARY KEY CHECK (id = 1),
			show_prices INTEGER NOT NULL DEFAULT 1 CHECK (show_prices IN (0, 1)),
			currency TEXT NOT NULL DEFAULT 'RUB'
				CHECK (currency IN ('RUB', 'USD', 'ARS')),
			brand_name TEXT NOT NULL DEFAULT 'Tatiana al sabor',
			logo_url TEXT NOT NULL DEFAULT '',
			show_logo INTEGER NOT NULL DEFAULT 0 CHECK (show_logo IN (0, 1)),
			hero_photo_url TEXT NOT NULL DEFAULT '',
			contacts_json TEXT NOT NULL DEFAULT '[]',
			hero_copy_json TEXT NOT NULL DEFAULT '',
			updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		);

		INSERT INTO site_settings (
			id, show_prices, brand_name, contacts_json, hero_copy_json
		) VALUES (
			1, 0, 'Старый бренд', '[{"name":"Телефон","value":"+7"}]',
			'{"title":"Старый заголовок"}'
		);
	`); err != nil {
		t.Fatalf("create legacy settings: %v", err)
	}

	if err := InitSchema(db); err != nil {
		t.Fatalf("migrate legacy settings: %v", err)
	}

	var (
		brandName    string
		contactsJSON string
		heroCopyJSON string
		galleryCopy  string
		coverageJSON string
		stepsJSON    string
		stepsCopy    string
	)
	if err := db.QueryRow(`
		SELECT brand_name, contacts_json, hero_copy_json, gallery_copy_json,
		       coverage_json, steps_json, steps_copy_json
		FROM site_settings
		WHERE id = 1
	`).Scan(&brandName, &contactsJSON, &heroCopyJSON, &galleryCopy, &coverageJSON, &stepsJSON, &stepsCopy); err != nil {
		t.Fatalf("read migrated settings: %v", err)
	}

	if brandName != "Старый бренд" {
		t.Fatalf("brand name = %q, want the preserved value", brandName)
	}
	if contactsJSON != `[{"name":"Телефон","value":"+7"}]` {
		t.Fatalf("contacts = %q, want the preserved list", contactsJSON)
	}
	if heroCopyJSON != `{"title":"Старый заголовок"}` {
		t.Fatalf("hero copy = %q, want the preserved overrides", heroCopyJSON)
	}
	if galleryCopy != "" {
		t.Fatalf("gallery copy = %q, want an empty default", galleryCopy)
	}
	if coverageJSON != "" {
		t.Fatalf("coverage json = %q, want an empty default", coverageJSON)
	}
	if stepsJSON != "" {
		t.Fatalf("steps json = %q, want an empty default", stepsJSON)
	}
	if stepsCopy != "" {
		t.Fatalf("steps copy json = %q, want an empty default", stepsCopy)
	}
}
