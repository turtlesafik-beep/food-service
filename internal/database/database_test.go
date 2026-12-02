package database

import (
	"strings"
	"testing"
)

func TestDSNQueuesConcurrentWriters(t *testing.T) {
	dsn := DSN("/tmp/orders.db")

	required := []string{
		"_txlock=immediate",
		"_pragma=busy_timeout(5000)",
		"_pragma=journal_mode(WAL)",
		"_pragma=foreign_keys(1)",
	}
	for _, value := range required {
		if !strings.Contains(dsn, value) {
			t.Errorf("DSN %q does not contain %q", dsn, value)
		}
	}
}
