package monitoring

import (
	"context"
	"path/filepath"
	"testing"

	"food-service/internal/database"
)

func TestSystemCollectorReadsDatabaseAndServer(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "orders.db")
	db, err := database.ConnectAt(dbPath)
	if err != nil {
		t.Fatalf("connect database: %v", err)
	}
	defer db.Close()
	if err := database.InitSchema(db); err != nil {
		t.Fatalf("init schema: %v", err)
	}

	cfg := testConfig(t, []int64{101})
	cfg.DBPath = dbPath
	cfg.SiteURL = ""
	cfg.AppHealthURL = ""

	collector := newSystemCollector(cfg, db, nil)
	collector.cpuSampleDelay = 0

	snapshot, err := collector.Collect(context.Background())
	if err != nil {
		t.Fatalf("collect: %v", err)
	}
	if snapshot.Skipped {
		t.Fatalf("unexpected maintenance skip")
	}
	if !snapshot.DBOK {
		t.Fatalf("database is not readable: %s", snapshot.DBErr)
	}
	if snapshot.JournalMode != "wal" {
		t.Fatalf("journal mode = %q, want wal", snapshot.JournalMode)
	}
	if snapshot.DBSize <= 0 {
		t.Fatalf("database size = %d", snapshot.DBSize)
	}
	if !snapshot.DiskOK || snapshot.DiskTotal == 0 {
		t.Fatalf("disk stats unavailable: %s", snapshot.DiskErr)
	}
	if !snapshot.MemOK || snapshot.MemTotal == 0 {
		t.Fatalf("memory stats unavailable: %s", snapshot.MemErr)
	}

	if err := collector.QuickCheck(context.Background()); err != nil {
		t.Fatalf("quick check: %v", err)
	}
}
