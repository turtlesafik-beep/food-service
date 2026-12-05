package backup

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strings"
)

const (
	photoURLPrefix = "/media/dishes/"

	manifestFormat        = "food-service-backup"
	manifestFormatVersion = 1
)

// tableSpec is the allowlist of business tables copied by backup and restore.
// notification_outbox is deliberately absent: it is technical delivery state
// and must never be restored from an old archive. restore_state is service
// state and site_settings is global site configuration; both are also never
// copied as tables, so site settings survive a restore. The logo fields are
// the exception: they are stored in the manifest together with the archived
// logo file so branding can be restored atomically with the photos.
type tableSpec struct {
	name    string
	columns []string
	// optional tables may be absent from archives created before the feature
	// existed. A missing optional table restores as an empty table.
	optional bool
}

// businessTables is in parent -> child order, which is also the INSERT order.
var businessTables = []tableSpec{
	{
		name: "dishes",
		columns: []string{
			"id", "name", "description", "weight_grams", "price",
			"is_available", "menu_type", "previous_menu_type", "emoji", "photo_url",
		},
	},
	{
		name:    "categories",
		columns: []string{"id", "name", "name_key", "menu_type"},
	},
	{
		name:    "ingredients",
		columns: []string{"id", "name", "name_key", "unit"},
	},
	{
		name:    "dish_categories",
		columns: []string{"id", "dish_id", "category_id"},
	},
	{
		name:    "dish_ingredients",
		columns: []string{"id", "dish_id", "ingredient_id", "quantity"},
	},
	{
		name: "orders",
		columns: []string{
			"id", "token_hash", "token", "customer_name",
			"customer_phone", "buyer", "comment", "created_at",
			"show_prices", "currency", "total",
		},
	},
	{
		name: "order_items",
		columns: []string{
			"id", "order_id", "dish_id", "dish_name", "description",
			"weight_grams", "quantity", "unit_price", "line_total",
		},
	},
	{
		name:    "order_ingredients",
		columns: []string{"id", "order_item_id", "ingredient_name", "unit", "quantity"},
	},
	{
		name:     "order_ingredient_checks",
		columns:  []string{"id", "order_id", "ingredient_name", "unit", "created_at"},
		optional: true,
	},
	{
		name: "order_custom_dishes",
		columns: []string{
			"id", "order_id", "name", "description", "quantity", "created_at",
		},
		optional: true,
	},
	{
		name:     "order_custom_dish_ingredients",
		columns:  []string{"id", "custom_dish_id", "ingredient_id", "ingredient_name", "quantity_text"},
		optional: true,
	},
	{
		name:     "gallery_photos",
		columns:  []string{"id", "filename", "description", "created_at", "sort_order", "kind", "video_filename"},
		optional: true,
	},
}

func tableByName(name string) (tableSpec, bool) {
	for _, table := range businessTables {
		if table.name == name {
			return table, true
		}
	}
	return tableSpec{}, false
}

func quoteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// schemaFingerprint describes every user-data table except service state that
// is intentionally not archived. notification_outbox is technical delivery
// state, restore_state is restore bookkeeping and site_settings is a global
// site configuration that must survive a restore. All three are excluded from
// the archive, so they are excluded from the fingerprint too. This keeps
// archives created before site_settings existed compatible. The archive is
// accepted only when this fingerprint exactly matches the running application.
func schemaFingerprint(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}) (string, error) {
	return schemaFingerprintCustom(ctx, q, nil, nil, nil)
}

// orderSnapshotColumns are additive order columns introduced with the
// immutable order snapshot. Archives created before the feature do not have
// them; they are ignored when comparing such an archive with the current
// schema.
var orderSnapshotColumns = map[string]map[string]bool{
	"orders": {
		"show_prices": true,
		"currency":    true,
		"total":       true,
	},
	"order_items": {
		"description": true,
		"line_total":  true,
	},
}

// archiveHasOrderSnapshot reports whether an archive database contains the
// complete immutable-order feature. Partial schemas are treated as legacy so a
// half-applied feature never blocks a restore.
func archiveHasOrderSnapshot(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}) (bool, error) {
	for table, columns := range orderSnapshotColumns {
		for column := range columns {
			exists, err := columnExists(ctx, q, table, column)
			if err != nil {
				return false, err
			}
			if !exists {
				return false, nil
			}
		}
	}
	return true, nil
}

// schemaProfile projects the current schema to the feature set an archive was
// created with. This keeps older archives restorable after additive columns or
// tables were introduced.
type schemaProfile struct {
	excludeGallery          bool
	legacyGallery           bool
	excludeOrderSnapshot    bool
	excludeBuyer            bool
	excludeIngredientChecks bool
	excludeCustomDishes     bool
}

func (p schemaProfile) fingerprint(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}) (string, error) {
	excluded := make(map[string]bool)
	if p.excludeGallery {
		excluded["gallery_photos"] = true
	}
	if p.excludeIngredientChecks {
		excluded["order_ingredient_checks"] = true
	}
	if p.excludeCustomDishes {
		excluded["order_custom_dishes"] = true
		excluded["order_custom_dish_ingredients"] = true
	}

	var overrides map[string][]columnInfo
	if p.legacyGallery {
		overrides = map[string][]columnInfo{
			"gallery_photos": {
				{name: "id", typ: "INTEGER"},
				{name: "filename", typ: "TEXT"},
				{name: "description", typ: "TEXT"},
				{name: "created_at", typ: "TEXT"},
				{name: "sort_order", typ: "INTEGER"},
			},
		}
	}

	var excludedColumns map[string]map[string]bool
	if p.excludeOrderSnapshot || p.excludeBuyer {
		excludedColumns = make(map[string]map[string]bool)
		if p.excludeOrderSnapshot {
			for table, columns := range orderSnapshotColumns {
				copied := make(map[string]bool, len(columns))
				for column := range columns {
					copied[column] = true
				}
				excludedColumns[table] = copied
			}
		}
		if p.excludeBuyer {
			if excludedColumns["orders"] == nil {
				excludedColumns["orders"] = make(map[string]bool)
			}
			excludedColumns["orders"]["buyer"] = true
		}
	}

	return schemaFingerprintCustom(ctx, q, excluded, overrides, excludedColumns)
}

func schemaFingerprintCustom(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, excluded map[string]bool, overrides map[string][]columnInfo, excludedColumns map[string]map[string]bool) (string, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT name
		FROM sqlite_master
		WHERE type = 'table'
		  AND name NOT LIKE 'sqlite_%'
		  AND name <> 'restore_state'
		  AND name <> 'notification_outbox'
		  AND name <> 'site_settings'
		ORDER BY name
	`)
	if err != nil {
		return "", fmt.Errorf("read schema tables: %w", err)
	}

	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return "", fmt.Errorf("scan schema table: %w", err)
		}
		tables = append(tables, name)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return "", fmt.Errorf("iterate schema tables: %w", err)
	}
	if err := rows.Close(); err != nil {
		return "", fmt.Errorf("close schema tables: %w", err)
	}

	var builder strings.Builder
	for _, table := range tables {
		if excluded[table] {
			continue
		}
		columns, overridden := overrides[table]
		if !overridden {
			var err error
			columns, err = tableColumns(ctx, q, table)
			if err != nil {
				return "", err
			}
		}

		skipColumns := excludedColumns[table]
		filtered := make([]columnInfo, 0, len(columns))
		for _, column := range columns {
			if skipColumns[column.name] {
				continue
			}
			filtered = append(filtered, column)
		}

		builder.WriteString(table)
		builder.WriteByte('(')
		for i, column := range filtered {
			if i > 0 {
				builder.WriteByte(',')
			}
			builder.WriteString(column.name)
			builder.WriteByte(':')
			builder.WriteString(strings.ToUpper(column.typ))
		}
		builder.WriteString(")\n")
	}

	sum := sha256.Sum256([]byte(builder.String()))
	return hex.EncodeToString(sum[:]), nil
}

type columnInfo struct {
	name string
	typ  string
}

func tableColumns(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, table string) ([]columnInfo, error) {
	rows, err := q.QueryContext(ctx, "PRAGMA table_info("+quoteIdent(table)+")")
	if err != nil {
		return nil, fmt.Errorf("read columns of %s: %w", table, err)
	}
	defer rows.Close()

	var columns []columnInfo
	for rows.Next() {
		var (
			cid        int
			name       string
			typ        string
			notNull    int
			defaultVal sql.NullString
			primaryKey int
		)
		if err := rows.Scan(&cid, &name, &typ, &notNull, &defaultVal, &primaryKey); err != nil {
			return nil, fmt.Errorf("scan column of %s: %w", table, err)
		}
		columns = append(columns, columnInfo{name: name, typ: typ})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate columns of %s: %w", table, err)
	}

	return columns, nil
}

type rowQuerier interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

type queryer interface {
	rowQuerier
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func countRows(ctx context.Context, q rowQuerier, table string) (int64, error) {
	var count int64
	if err := q.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+quoteIdent(table)).Scan(&count); err != nil {
		return 0, fmt.Errorf("count %s: %w", table, err)
	}
	return count, nil
}

func businessCounts(ctx context.Context, q rowQuerier) (map[string]int64, error) {
	counts := make(map[string]int64, len(businessTables))
	for _, table := range businessTables {
		if table.optional {
			exists, err := tableExists(ctx, q, table.name)
			if err != nil {
				return nil, err
			}
			if !exists {
				counts[table.name] = 0
				continue
			}
		}

		count, err := countRows(ctx, q, table.name)
		if err != nil {
			return nil, err
		}
		counts[table.name] = count
	}
	return counts, nil
}

func tableExists(ctx context.Context, q rowQuerier, table string) (bool, error) {
	var count int
	err := q.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`,
		table,
	).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("check table %s: %w", table, err)
	}
	return count > 0, nil
}

func columnExists(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, table, column string) (bool, error) {
	rows, err := q.QueryContext(ctx, "PRAGMA table_info("+quoteIdent(table)+")")
	if err != nil {
		return false, fmt.Errorf("read columns of %s: %w", table, err)
	}
	defer rows.Close()

	for rows.Next() {
		var (
			cid        int
			name       string
			typ        string
			notNull    int
			defaultVal sql.NullString
			primaryKey int
		)
		if err := rows.Scan(&cid, &name, &typ, &notNull, &defaultVal, &primaryKey); err != nil {
			return false, fmt.Errorf("scan column of %s: %w", table, err)
		}
		if name == column {
			return true, nil
		}
	}
	if err := rows.Err(); err != nil {
		return false, fmt.Errorf("iterate columns of %s: %w", table, err)
	}
	return false, nil
}

// galleryVideoCount is stored in the manifest as an informational count. It is
// not a table, so older archives simply do not have it.
func galleryVideoCount(ctx context.Context, q queryer) (int64, error) {
	exists, err := tableExists(ctx, q, "gallery_photos")
	if err != nil {
		return 0, err
	}
	if !exists {
		return 0, nil
	}
	hasVideo, err := columnExists(ctx, q, "gallery_photos", "video_filename")
	if err != nil {
		return 0, err
	}
	if !hasVideo {
		return 0, nil
	}
	var count int64
	if err := q.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM gallery_photos WHERE video_filename <> ''`,
	).Scan(&count); err != nil {
		return 0, fmt.Errorf("count gallery videos: %w", err)
	}
	return count, nil
}

func photoName(photoURL string) (string, bool) {
	if !strings.HasPrefix(photoURL, photoURLPrefix) {
		return "", false
	}

	name := strings.TrimPrefix(photoURL, photoURLPrefix)
	if !validPhotoName(name) {
		return "", false
	}
	return name, true
}

// validGalleryPhotoName accepts generated gallery images and original gallery
// videos. SVG and arbitrary upload types are never valid there.
func validGalleryPhotoName(name string) bool {
	return validGalleryImageName(name) || validGalleryVideoName(name)
}

func validGalleryImageName(name string) bool {
	if name == "" || name != filepath.Base(name) {
		return false
	}
	if strings.ContainsAny(name, `/\`) || strings.ContainsRune(name, 0) {
		return false
	}
	if name == "." || name == ".." {
		return false
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg", ".png", ".webp":
		return true
	default:
		return false
	}
}

func validGalleryVideoName(name string) bool {
	if name == "" || name != filepath.Base(name) {
		return false
	}
	if strings.ContainsAny(name, `/\`) || strings.ContainsRune(name, 0) {
		return false
	}
	if name == "." || name == ".." {
		return false
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".mp4", ".mov":
		return true
	default:
		return false
	}
}

func validPhotoName(name string) bool {
	if name == "" || name != filepath.Base(name) {
		return false
	}
	if strings.ContainsAny(name, `/\`) || strings.ContainsRune(name, 0) {
		return false
	}
	if name == "." || name == ".." {
		return false
	}

	// SVG is allowed because the site logo can be stored as a transparent
	// vector file next to the raster dish photos.
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg", ".png", ".webp", ".svg":
		return true
	default:
		return false
	}
}
