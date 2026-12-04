package orders

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"food-service/internal/database"
)

func newServiceAtPath(t *testing.T, path, dsn string) *Service {
	t.Helper()

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() {
		db.Close()
	})

	if err := database.InitSchema(db); err != nil {
		t.Fatalf("init test schema: %v", err)
	}

	return &Service{DB: db}
}

func lockTestDatabase(t *testing.T, dsn string) *sql.Conn {
	t.Helper()

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatalf("open lock connection: %v", err)
	}
	db.SetMaxOpenConns(1)

	conn, err := db.Conn(context.Background())
	if err != nil {
		db.Close()
		t.Fatalf("get lock connection: %v", err)
	}

	if _, err := conn.ExecContext(context.Background(), "BEGIN IMMEDIATE"); err != nil {
		conn.Close()
		db.Close()
		t.Fatalf("lock database: %v", err)
	}

	t.Cleanup(func() {
		_, _ = conn.ExecContext(context.Background(), "ROLLBACK")
		conn.Close()
		db.Close()
	})

	return conn
}

func TestCreateOrderHandlesSimultaneousCheckouts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	service := newServiceAtPath(t, path, database.DSN(path))
	dishID := seedDishForOrder(t, service, "Борщ", 300)

	const workers = 12

	start := make(chan struct{})
	errs := make(chan error, workers)

	var wait sync.WaitGroup
	wait.Add(workers)

	for i := 0; i < workers; i++ {
		go func(index int) {
			defer wait.Done()
			<-start

			_, err := service.CreateOrder(CreateOrderRequest{
				CustomerName:  fmt.Sprintf("Гость %d", index),
				CustomerPhone: "+79991234567",
				Buyer:         BuyerSelf,
				Items:         []OrderItemInput{{DishID: dishID, Quantity: 1}},
			})
			if err != nil {
				errs <- err
			}
		}(i)
	}

	close(start)
	wait.Wait()
	close(errs)

	for err := range errs {
		t.Errorf("simultaneous CreateOrder error: %v", err)
	}

	if got := countRows(t, service, `SELECT COUNT(*) FROM orders`); got != workers {
		t.Fatalf("orders after simultaneous checkouts = %d, want %d", got, workers)
	}
}

func TestCreateOrderReportsPersistentDatabaseLockAsTemporary(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")

	// A tiny busy timeout keeps the test fast: every attempt fails almost
	// immediately and the retry budget is exercised instead of waiting five
	// seconds per attempt.
	dsn := "file:" + path + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(1)&_pragma=journal_mode(WAL)&_txlock=immediate"
	service := newServiceAtPath(t, path, dsn)
	dishID := seedDishForOrder(t, service, "Борщ", 300)

	lockTestDatabase(t, database.DSN(path))

	_, err := service.CreateOrder(CreateOrderRequest{
		CustomerName:  "Иван",
		CustomerPhone: "+79991234567",
		Buyer:         BuyerSelf,
		Items:         []OrderItemInput{{DishID: dishID, Quantity: 1}},
	})
	if !errors.Is(err, ErrTemporarilyUnavailable) {
		t.Fatalf("CreateOrder error = %v, want ErrTemporarilyUnavailable", err)
	}

	if got := countRows(t, service, `SELECT COUNT(*) FROM orders`); got != 0 {
		t.Fatalf("orders after failed checkout = %d, want 0", got)
	}
}

func TestCreateOrderHandlerReturnsServiceUnavailableForPersistentLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	dsn := "file:" + path + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(1)&_pragma=journal_mode(WAL)&_txlock=immediate"
	service := newServiceAtPath(t, path, dsn)
	dishID := seedDishForOrder(t, service, "Борщ", 300)

	lockTestDatabase(t, database.DSN(path))

	handler := &Handler{Service: service}
	request := httptest.NewRequest(
		http.MethodPost,
		"/api/orders",
		strings.NewReader(string(marshalOrderRequest(t, CreateOrderRequest{
			CustomerName:  "Иван",
			CustomerPhone: "+79991234567",
			Buyer:         BuyerSelf,
			Items:         []OrderItemInput{{DishID: dishID, Quantity: 1}},
		}))),
	)
	recorder := httptest.NewRecorder()

	handler.CreateOrder(recorder, request)

	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d; body = %q", recorder.Code, http.StatusServiceUnavailable, recorder.Body.String())
	}
	if got := recorder.Header().Get("Retry-After"); got != "2" {
		t.Fatalf("Retry-After = %q, want %q", got, "2")
	}
	if got := strings.TrimSpace(recorder.Body.String()); got != "order service is temporarily busy" {
		t.Fatalf("body = %q, want generic temporary-busy message", got)
	}
}
