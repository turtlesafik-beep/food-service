package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// SchemaVersion is stored in PRAGMA user_version. Backup archives carry the
// same value and the table/column fingerprint, so an archive can only be
// restored into a compatible application schema.
const SchemaVersion = 1

func InitSchema(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS dishes (
		id INTEGER PRIMARY KEY,
		name TEXT NOT NULL,
		description TEXT NOT NULL,
		weight_grams INTEGER CHECK(weight_grams > 0),
		-- An absent price is stored as NULL, not as zero. This keeps a dish
		-- without a known price distinct from a genuinely free dish.
		price INTEGER CHECK(price >= 0),
		is_available INTEGER NOT NULL DEFAULT 1,
		menu_type TEXT NOT NULL DEFAULT 'home'
			CHECK(menu_type IN ('home', 'banquet', 'both', 'hidden')),
		previous_menu_type TEXT NOT NULL DEFAULT '',
		emoji TEXT NOT NULL DEFAULT '🍽️',
		photo_url TEXT NOT NULL DEFAULT ''
	);

	CREATE TABLE IF NOT EXISTS categories (
		id INTEGER PRIMARY KEY,
		name TEXT NOT NULL,
		name_key TEXT NOT NULL,
		menu_type TEXT NOT NULL
			CHECK(menu_type IN ('home', 'banquet')),
		UNIQUE(menu_type, name_key)
	);

	CREATE TABLE IF NOT EXISTS ingredients (
		id INTEGER PRIMARY KEY,
		name TEXT NOT NULL,
		name_key TEXT NOT NULL UNIQUE,
		unit TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS dish_ingredients (
		id INTEGER PRIMARY KEY,
		dish_id INTEGER NOT NULL,
		ingredient_id INTEGER NOT NULL,
		quantity REAL NOT NULL CHECK(quantity > 0),
		FOREIGN KEY (dish_id) REFERENCES dishes(id),
		FOREIGN KEY (ingredient_id) REFERENCES ingredients(id),
		UNIQUE(dish_id, ingredient_id)
	);

	CREATE TABLE IF NOT EXISTS dish_categories (
		id INTEGER PRIMARY KEY,
		dish_id INTEGER NOT NULL,
		category_id INTEGER NOT NULL,
		FOREIGN KEY (dish_id) REFERENCES dishes(id) ON DELETE CASCADE,
		FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE CASCADE,
		UNIQUE(dish_id, category_id)
	);

	CREATE TABLE IF NOT EXISTS orders (
		id INTEGER PRIMARY KEY,
		token_hash TEXT NOT NULL UNIQUE,
		token TEXT NOT NULL DEFAULT '',
		customer_name TEXT NOT NULL DEFAULT '',
		customer_phone TEXT NOT NULL DEFAULT '',
		-- Empty means the order was placed before the buyer question existed.
		buyer TEXT NOT NULL DEFAULT ''
			CHECK (buyer IN ('', 'self', 'company')),
		comment TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
		-- Price visibility and currency are frozen with the order. Changing
		-- site_settings later must not alter an already placed order.
		show_prices INTEGER NOT NULL DEFAULT 1 CHECK (show_prices IN (0, 1)),
		currency TEXT NOT NULL DEFAULT 'RUB',
		-- NULL means the order has no trustworthy total: prices were hidden,
		-- or at least one ordered dish had no known price.
		total INTEGER CHECK(total >= 0)
	);

	CREATE TABLE IF NOT EXISTS order_items (
		id INTEGER PRIMARY KEY,
		order_id INTEGER NOT NULL,
		dish_id INTEGER,
		dish_name TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		weight_grams INTEGER,
		quantity REAL NOT NULL CHECK(quantity > 0),
		-- NULL means the dish had no known price when the order was placed.
		unit_price INTEGER CHECK(unit_price >= 0),
		-- Frozen cost of the whole position at checkout time.
		line_total INTEGER CHECK(line_total >= 0),
		FOREIGN KEY (order_id) REFERENCES orders(id),
		FOREIGN KEY (dish_id) REFERENCES dishes(id)
	);

	CREATE TABLE IF NOT EXISTS order_ingredients (
		id INTEGER PRIMARY KEY,
		order_item_id INTEGER NOT NULL,
		ingredient_name TEXT NOT NULL,
		unit TEXT NOT NULL,
		quantity REAL NOT NULL CHECK(quantity > 0),
		FOREIGN KEY (order_item_id) REFERENCES order_items(id)
	);

	-- Shopping marks are operational state shared by everyone who opens the
	-- order link. A row exists only while the ingredient is marked as bought.
	CREATE TABLE IF NOT EXISTS order_ingredient_checks (
		id INTEGER PRIMARY KEY,
		order_id INTEGER NOT NULL,
		ingredient_name TEXT NOT NULL,
		unit TEXT NOT NULL,
		created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE,
		UNIQUE(order_id, ingredient_name, unit)
	);

	-- Customer-authored dishes live outside the catalog. They are frozen with
	-- the order and never affect dish prices, catalog recipes or ingredient
	-- statistics. The ingredient row keeps an optional reference to the
	-- catalog ingredient plus its own name snapshot, so later catalog changes
	-- cannot rewrite a placed order.
	CREATE TABLE IF NOT EXISTS order_custom_dishes (
		id INTEGER PRIMARY KEY,
		order_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		quantity INTEGER NOT NULL CHECK(quantity > 0),
		created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS order_custom_dish_ingredients (
		id INTEGER PRIMARY KEY,
		custom_dish_id INTEGER NOT NULL,
		-- NULL means the customer typed a name that is not in the catalog.
		ingredient_id INTEGER,
		ingredient_name TEXT NOT NULL,
		quantity_text TEXT NOT NULL,
		FOREIGN KEY (custom_dish_id) REFERENCES order_custom_dishes(id) ON DELETE CASCADE,
		FOREIGN KEY (ingredient_id) REFERENCES ingredients(id) ON DELETE SET NULL
	);

	-- Global public site settings. The table always contains exactly one row.
	-- Backup treats it as service state, so restoring an archive never changes
	-- the site settings and archives created before this table existed remain
	-- compatible.
	CREATE TABLE IF NOT EXISTS site_settings (
		id INTEGER PRIMARY KEY CHECK (id = 1),
		show_prices INTEGER NOT NULL DEFAULT 1 CHECK (show_prices IN (0, 1)),
		currency TEXT NOT NULL DEFAULT 'RUB'
			CHECK (currency IN ('RUB', 'USD', 'ARS')),
		brand_name TEXT NOT NULL DEFAULT 'Tatiana al sabor',
		logo_url TEXT NOT NULL DEFAULT '',
		show_logo INTEGER NOT NULL DEFAULT 0 CHECK (show_logo IN (0, 1)),
		hero_photo_url TEXT NOT NULL DEFAULT '',
		contacts_json TEXT NOT NULL DEFAULT '[]',
		-- Only administrator overrides of the welcome block are stored here.
		-- The original texts are code constants and never enter this column.
		hero_copy_json TEXT NOT NULL DEFAULT '',
		-- Only administrator overrides of the gallery title block are stored
		-- here. The original gallery texts are code constants as well.
		gallery_copy_json TEXT NOT NULL DEFAULT '',
		-- Only administrator overrides of the coverage page heading block are
		-- stored here. The original coverage texts are code constants as well.
		coverage_copy_json TEXT NOT NULL DEFAULT '',
		-- Served barrio identifiers from the local Buenos Aires coverage data.
		-- An empty value means "not configured yet" (all zones served).
		coverage_json TEXT NOT NULL DEFAULT '',
		-- Ordered administrator steps of the public "how it works" block.
		-- An empty value means the built-in three steps are used.
		steps_json TEXT NOT NULL DEFAULT '',
		-- Only administrator overrides of the "how it works" heading are
		-- stored here. The original texts are code constants as well.
		steps_copy_json TEXT NOT NULL DEFAULT '',
		updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	-- Public event photo gallery. Files live in UPLOAD_DIR/../gallery and are
	-- referenced by a generated, safe filename. sort_order is ascending; new
	-- photos receive a smaller value so they appear at the top.
	CREATE TABLE IF NOT EXISTS gallery_photos (
		id INTEGER PRIMARY KEY,
		filename TEXT NOT NULL UNIQUE,
		description TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
		sort_order INTEGER NOT NULL DEFAULT 0,
		-- Photos keep filename as the image. Videos use filename for the
		-- poster so older clients keep displaying an image, and store the
		-- original video in video_filename.
		kind TEXT NOT NULL DEFAULT 'photo',
		video_filename TEXT NOT NULL DEFAULT ''
	);

	CREATE TABLE IF NOT EXISTS notification_outbox (
		id INTEGER PRIMARY KEY,
		order_id INTEGER NOT NULL,
		recipient_id INTEGER NOT NULL,
		-- Immutable identity of this exact delivery attempt. A numeric id may
		-- be reused by SQLite after a row is deleted, so completion updates
		-- must match both id and job_token.
		job_token TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL DEFAULT 'pending'
			CHECK (status IN ('pending', 'sent', 'failed')),
		attempts INTEGER NOT NULL DEFAULT 0,
		next_attempt_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
		last_error TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
		sent_at TEXT,
		FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE,
		UNIQUE(order_id, recipient_id)
	);

	-- Service table. The ID of the last successfully applied restore is written
	-- in the same SQLite transaction as the restored data. It is the source of
	-- truth for crash recovery when the process dies between the SQLite COMMIT
	-- and filesystem journal cleanup.
	CREATE TABLE IF NOT EXISTS restore_state (
		id INTEGER PRIMARY KEY CHECK (id = 1),
		restore_id TEXT NOT NULL,
		applied_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_dish_ingredients_dish_id
		ON dish_ingredients(dish_id);
	CREATE INDEX IF NOT EXISTS idx_dish_ingredients_ingredient_id
		ON dish_ingredients(ingredient_id);
	CREATE INDEX IF NOT EXISTS idx_order_items_order_id
		ON order_items(order_id);
	CREATE INDEX IF NOT EXISTS idx_order_ingredients_order_item_id
		ON order_ingredients(order_item_id);
	CREATE INDEX IF NOT EXISTS idx_order_ingredient_checks_order_id
		ON order_ingredient_checks(order_id);
	CREATE INDEX IF NOT EXISTS idx_order_custom_dishes_order_id
		ON order_custom_dishes(order_id);
	CREATE INDEX IF NOT EXISTS idx_order_custom_dish_ingredients_dish_id
		ON order_custom_dish_ingredients(custom_dish_id);
	CREATE INDEX IF NOT EXISTS idx_notification_outbox_due
		ON notification_outbox(status, next_attempt_at);
	CREATE INDEX IF NOT EXISTS idx_orders_customer_phone
		ON orders(customer_phone);
	CREATE INDEX IF NOT EXISTS idx_orders_created_at
		ON orders(created_at);
	CREATE INDEX IF NOT EXISTS idx_categories_menu_type
		ON categories(menu_type);
	CREATE INDEX IF NOT EXISTS idx_dish_categories_dish_id
		ON dish_categories(dish_id);
	CREATE INDEX IF NOT EXISTS idx_dish_categories_category_id
		ON dish_categories(category_id);
	CREATE INDEX IF NOT EXISTS idx_gallery_photos_order
		ON gallery_photos(sort_order, id);
	`

	_, err := db.Exec(query)
	if err != nil {
		return fmt.Errorf("initialize database schema: %w", err)
	}

	// Older installations have no settings row yet. Insert the safe defaults
	// once; an existing row is never overwritten.
	if _, err := db.Exec(`
		INSERT OR IGNORE INTO site_settings (id, show_prices, currency)
		VALUES (1, 1, 'RUB')
	`); err != nil {
		return fmt.Errorf("initialize site settings: %w", err)
	}

	// CREATE TABLE IF NOT EXISTS does not add columns to an existing database.
	// Add the brand name before the currency migration so that migration can
	// copy it into the rebuilt table.
	if err := ensureColumn(
		db,
		"site_settings",
		"brand_name",
		"TEXT NOT NULL DEFAULT 'Tatiana al sabor'",
	); err != nil {
		return fmt.Errorf("add site_settings.brand_name column: %w", err)
	}
	if err := ensureColumn(
		db,
		"site_settings",
		"logo_url",
		"TEXT NOT NULL DEFAULT ''",
	); err != nil {
		return fmt.Errorf("add site_settings.logo_url column: %w", err)
	}
	if err := ensureColumn(
		db,
		"site_settings",
		"show_logo",
		"INTEGER NOT NULL DEFAULT 0 CHECK (show_logo IN (0, 1))",
	); err != nil {
		return fmt.Errorf("add site_settings.show_logo column: %w", err)
	}
	if err := ensureColumn(
		db,
		"site_settings",
		"hero_photo_url",
		"TEXT NOT NULL DEFAULT ''",
	); err != nil {
		return fmt.Errorf("add site_settings.hero_photo_url column: %w", err)
	}

	if err := migrateSiteSettingsCurrency(db); err != nil {
		return fmt.Errorf("migrate site settings currency: %w", err)
	}

	// Added after the currency migration on purpose: databases that still need
	// the table rebuild get the contacts column here, with an empty default.
	// Existing installations therefore keep every other setting unchanged.
	if err := ensureColumn(
		db,
		"site_settings",
		"contacts_json",
		"TEXT NOT NULL DEFAULT '[]'",
	); err != nil {
		return fmt.Errorf("add site_settings.contacts_json column: %w", err)
	}
	if err := ensureColumn(
		db,
		"site_settings",
		"hero_copy_json",
		"TEXT NOT NULL DEFAULT ''",
	); err != nil {
		return fmt.Errorf("add site_settings.hero_copy_json column: %w", err)
	}
	if err := ensureColumn(
		db,
		"site_settings",
		"gallery_copy_json",
		"TEXT NOT NULL DEFAULT ''",
	); err != nil {
		return fmt.Errorf("add site_settings.gallery_copy_json column: %w", err)
	}
	if err := ensureColumn(
		db,
		"site_settings",
		"coverage_copy_json",
		"TEXT NOT NULL DEFAULT ''",
	); err != nil {
		return fmt.Errorf("add site_settings.coverage_copy_json column: %w", err)
	}
	if err := ensureColumn(
		db,
		"site_settings",
		"coverage_json",
		"TEXT NOT NULL DEFAULT ''",
	); err != nil {
		return fmt.Errorf("add site_settings.coverage_json column: %w", err)
	}
	if err := ensureColumn(
		db,
		"site_settings",
		"steps_json",
		"TEXT NOT NULL DEFAULT ''",
	); err != nil {
		return fmt.Errorf("add site_settings.steps_json column: %w", err)
	}
	if err := ensureColumn(
		db,
		"site_settings",
		"steps_copy_json",
		"TEXT NOT NULL DEFAULT ''",
	); err != nil {
		return fmt.Errorf("add site_settings.steps_copy_json column: %w", err)
	}

	// Gallery videos reuse the photo table. The two columns are additive:
	// existing photographs read as kind=photo with no video file.
	if err := ensureColumn(
		db,
		"gallery_photos",
		"kind",
		"TEXT NOT NULL DEFAULT 'photo'",
	); err != nil {
		return fmt.Errorf("add gallery_photos.kind column: %w", err)
	}
	if err := ensureColumn(
		db,
		"gallery_photos",
		"video_filename",
		"TEXT NOT NULL DEFAULT ''",
	); err != nil {
		return fmt.Errorf("add gallery_photos.video_filename column: %w", err)
	}

	// CREATE TABLE IF NOT EXISTS не добавляет новые колонки в уже существующую БД.
	if err := ensureColumn(db, "orders", "token", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return fmt.Errorf("add orders.token column: %w", err)
	}
	// Existing orders predate the buyer question and stay readable with an
	// empty value instead of gaining a fabricated selection.
	if err := ensureColumn(
		db,
		"orders",
		"buyer",
		"TEXT NOT NULL DEFAULT '' CHECK (buyer IN ('', 'self', 'company'))",
	); err != nil {
		return fmt.Errorf("add orders.buyer column: %w", err)
	}
	// The order snapshot is additive: existing orders keep their stored prices
	// and receive the historical default that prices were visible.
	if err := ensureColumn(db, "orders", "show_prices", "INTEGER NOT NULL DEFAULT 1 CHECK (show_prices IN (0, 1))"); err != nil {
		return fmt.Errorf("add orders.show_prices column: %w", err)
	}
	if err := ensureColumn(db, "orders", "currency", "TEXT NOT NULL DEFAULT 'RUB'"); err != nil {
		return fmt.Errorf("add orders.currency column: %w", err)
	}
	if err := ensureColumn(db, "orders", "total", "INTEGER CHECK(total >= 0)"); err != nil {
		return fmt.Errorf("add orders.total column: %w", err)
	}
	if err := ensureColumn(db, "order_items", "description", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return fmt.Errorf("add order_items.description column: %w", err)
	}
	if err := ensureColumn(db, "order_items", "line_total", "INTEGER CHECK(line_total >= 0)"); err != nil {
		return fmt.Errorf("add order_items.line_total column: %w", err)
	}
	if err := ensureColumn(db, "dishes", "photo_url", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return fmt.Errorf("add dishes.photo_url column: %w", err)
	}
	if err := ensureColumn(
		db,
		"dishes",
		"menu_type",
		"TEXT NOT NULL DEFAULT 'home' CHECK(menu_type IN ('home', 'banquet', 'both', 'hidden'))",
	); err != nil {
		return fmt.Errorf("add dishes.menu_type column: %w", err)
	}
	if err := ensureColumn(
		db,
		"dishes",
		"previous_menu_type",
		"TEXT NOT NULL DEFAULT ''",
	); err != nil {
		return fmt.Errorf("add dishes.previous_menu_type column: %w", err)
	}
	if err := ensureColumn(
		db,
		"notification_outbox",
		"job_token",
		"TEXT NOT NULL DEFAULT ''",
	); err != nil {
		return fmt.Errorf("add notification_outbox.job_token column: %w", err)
	}

	// Older databases declared price and unit_price as NOT NULL. SQLite cannot
	// drop that constraint in place, so rebuild the two tables once. The change
	// is data-compatible: existing amounts are copied unchanged, and the backup
	// fingerprint only covers column names/types, so old archives still match.
	if err := migrateNullablePriceColumns(db); err != nil {
		return fmt.Errorf("migrate nullable price columns: %w", err)
	}

	// Backfill rows created before job_token existed. The trigger gives every
	// future row a non-empty identity even when it is inserted without an
	// explicit token (for example from a migration or a test fixture).
	if _, err := db.Exec(`
		UPDATE notification_outbox
		SET job_token = lower(hex(randomblob(16)))
		WHERE job_token = '';

		CREATE TRIGGER IF NOT EXISTS trg_notification_outbox_job_token
		AFTER INSERT ON notification_outbox
		WHEN NEW.job_token = ''
		BEGIN
			UPDATE notification_outbox
			SET job_token = lower(hex(randomblob(16)))
			WHERE id = NEW.id;
		END;
	`); err != nil {
		return fmt.Errorf("initialize notification job identity: %w", err)
	}

	if err := syncDishVisibility(db); err != nil {
		return err
	}

	if _, err := db.Exec(fmt.Sprintf("PRAGMA user_version = %d", SchemaVersion)); err != nil {
		return fmt.Errorf("set schema version: %w", err)
	}

	return nil
}

// syncDishVisibility keeps the two historical hiding mechanisms consistent:
// a hidden dish is never published, and an unpublished dish is always hidden.
// previous_menu_type stores the menu the dish belonged to before it was hidden.
func syncDishVisibility(db *sql.DB) error {
	_, err := db.Exec(`
		UPDATE dishes
		SET previous_menu_type = menu_type
		WHERE menu_type <> 'hidden'
		  AND previous_menu_type NOT IN ('home', 'banquet', 'both');

		UPDATE dishes
		SET menu_type = 'hidden',
		    previous_menu_type = CASE
		        WHEN previous_menu_type IN ('home', 'banquet', 'both') THEN previous_menu_type
		        WHEN menu_type IN ('home', 'banquet', 'both') THEN menu_type
		        ELSE 'home'
		    END
		WHERE is_available = 0
		  AND menu_type <> 'hidden';

		UPDATE dishes
		SET is_available = 0
		WHERE menu_type = 'hidden';

		UPDATE dishes
		SET previous_menu_type = 'home'
		WHERE menu_type = 'hidden'
		  AND previous_menu_type NOT IN ('home', 'banquet', 'both');
	`)
	if err != nil {
		return fmt.Errorf("sync dish visibility: %w", err)
	}

	return nil
}

// migrateSiteSettingsCurrency rebuilds site_settings when it was created with
// the short-lived MXN currency. SQLite cannot alter a CHECK constraint in
// place, so the table is recreated inside one transaction and old MXN values
// are rewritten as ARS. Prices are not involved.
func migrateSiteSettingsCurrency(db *sql.DB) error {
	var tableSQL string
	err := db.QueryRow(
		`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'site_settings'`,
	).Scan(&tableSQL)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if strings.Contains(strings.ToUpper(tableSQL), "'ARS'") {
		return nil
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DROP TABLE IF EXISTS site_settings_migrated`); err != nil {
		return err
	}
	if _, err := tx.Exec(`
		CREATE TABLE site_settings_migrated (
			id INTEGER PRIMARY KEY CHECK (id = 1),
			show_prices INTEGER NOT NULL DEFAULT 1 CHECK (show_prices IN (0, 1)),
			currency TEXT NOT NULL DEFAULT 'RUB'
				CHECK (currency IN ('RUB', 'USD', 'ARS')),
			brand_name TEXT NOT NULL DEFAULT 'Tatiana al sabor',
			logo_url TEXT NOT NULL DEFAULT '',
			show_logo INTEGER NOT NULL DEFAULT 0 CHECK (show_logo IN (0, 1)),
			hero_photo_url TEXT NOT NULL DEFAULT '',
			updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		)
	`); err != nil {
		return err
	}
	if _, err := tx.Exec(`
		INSERT INTO site_settings_migrated (id, show_prices, currency, brand_name, logo_url, show_logo, hero_photo_url, updated_at)
		SELECT id,
		       show_prices,
		       CASE
		           WHEN currency = 'MXN' THEN 'ARS'
		           WHEN currency IN ('RUB', 'USD', 'ARS') THEN currency
		           ELSE 'RUB'
		       END,
		       brand_name,
		       logo_url,
		       show_logo,
		       hero_photo_url,
		       updated_at
		FROM site_settings
	`); err != nil {
		return err
	}
	if _, err := tx.Exec(`DROP TABLE site_settings`); err != nil {
		return err
	}
	if _, err := tx.Exec(`ALTER TABLE site_settings_migrated RENAME TO site_settings`); err != nil {
		return err
	}

	return tx.Commit()
}

// migrateNullablePriceColumns rebuilds dishes and order_items when they were
// created with NOT NULL price columns. The migration runs on one dedicated
// connection with foreign keys temporarily disabled so dropping the old parent
// tables cannot cascade into child rows. All data is copied verbatim.
func migrateNullablePriceColumns(db *sql.DB) error {
	needsDishes, err := columnIsNotNull(db, "dishes", "price")
	if err != nil {
		return err
	}
	needsOrderItems, err := columnIsNotNull(db, "order_items", "unit_price")
	if err != nil {
		return err
	}
	if !needsDishes && !needsOrderItems {
		return nil
	}

	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	if _, err := conn.ExecContext(ctx, `PRAGMA foreign_keys = OFF`); err != nil {
		return err
	}
	defer func() {
		_, _ = conn.ExecContext(context.Background(), `PRAGMA foreign_keys = ON`)
	}()

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if needsDishes {
		if _, err := tx.ExecContext(ctx, `DROP TABLE IF EXISTS dishes_nullable_price`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			CREATE TABLE dishes_nullable_price (
				id INTEGER PRIMARY KEY,
				name TEXT NOT NULL,
				description TEXT NOT NULL,
				weight_grams INTEGER CHECK(weight_grams > 0),
				price INTEGER CHECK(price >= 0),
				is_available INTEGER NOT NULL DEFAULT 1,
				menu_type TEXT NOT NULL DEFAULT 'home'
					CHECK(menu_type IN ('home', 'banquet', 'both', 'hidden')),
				previous_menu_type TEXT NOT NULL DEFAULT '',
				emoji TEXT NOT NULL DEFAULT '🍽️',
				photo_url TEXT NOT NULL DEFAULT ''
			)
		`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO dishes_nullable_price (
				id, name, description, weight_grams, price, is_available,
				menu_type, previous_menu_type, emoji, photo_url
			)
			SELECT
				id, name, description, weight_grams, price, is_available,
				menu_type, previous_menu_type, emoji, photo_url
			FROM dishes
		`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DROP TABLE dishes`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`ALTER TABLE dishes_nullable_price RENAME TO dishes`,
		); err != nil {
			return err
		}
	}

	if needsOrderItems {
		if _, err := tx.ExecContext(ctx, `DROP TABLE IF EXISTS order_items_nullable_price`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			CREATE TABLE order_items_nullable_price (
				id INTEGER PRIMARY KEY,
				order_id INTEGER NOT NULL,
				dish_id INTEGER,
				dish_name TEXT NOT NULL,
				description TEXT NOT NULL DEFAULT '',
				weight_grams INTEGER,
				quantity REAL NOT NULL CHECK(quantity > 0),
				unit_price INTEGER CHECK(unit_price >= 0),
				line_total INTEGER CHECK(line_total >= 0),
				FOREIGN KEY (order_id) REFERENCES orders(id),
				FOREIGN KEY (dish_id) REFERENCES dishes(id)
			)
		`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO order_items_nullable_price (
				id, order_id, dish_id, dish_name, description, weight_grams,
				quantity, unit_price, line_total
			)
			SELECT
				id, order_id, dish_id, dish_name, description, weight_grams,
				quantity, unit_price, line_total
			FROM order_items
		`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DROP TABLE order_items`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`ALTER TABLE order_items_nullable_price RENAME TO order_items`,
		); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			CREATE INDEX IF NOT EXISTS idx_order_items_order_id
				ON order_items(order_id)
		`); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// columnIsNotNull reports whether an existing column rejects NULL. Missing
// columns are treated as already compatible: ensureColumn adds them before the
// migration runs.
func columnIsNotNull(db *sql.DB, table, column string) (bool, error) {
	rows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return false, err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			cid        int
			name       string
			typ        string
			notNull    int
			defaultV   sql.NullString
			primaryKey int
		)
		if err := rows.Scan(&cid, &name, &typ, &notNull, &defaultV, &primaryKey); err != nil {
			return false, err
		}
		if name == column {
			return notNull != 0, nil
		}
	}
	if err := rows.Err(); err != nil {
		return false, err
	}
	return false, nil
}

func ensureColumn(db *sql.DB, table, column, definition string) error {
	rows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			cid        int
			name       string
			typ        string
			notNull    int
			defaultV   sql.NullString
			primaryKey int
		)

		if err := rows.Scan(&cid, &name, &typ, &notNull, &defaultV, &primaryKey); err != nil {
			return err
		}

		if name == column {
			return nil
		}
	}

	if err := rows.Err(); err != nil {
		return err
	}

	_, err = db.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table, column, definition))
	return err
}
