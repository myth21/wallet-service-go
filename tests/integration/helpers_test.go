package integration

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"

	"wallet-service-go/internal/handler"
	"wallet-service-go/internal/repository"
	"wallet-service-go/internal/service"
)

// Тесты используют реальный PostgreSQL. Если TEST_DATABASE_URL не задан, весь пакет пропускается — обычный `go test ./...` остаётся зелёным.
// Пример запуска:
// TEST_DATABASE_URL='postgres://wallet:wallet@127.0.0.1:5433/wallet?sslmode=disable' go test -race ./tests/integration/...
var (
	testDBOnce sync.Once
	testDB     *sql.DB
	testDBErr  error
)

const migrationLockKey = 20261208

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping integration tests")
	}

	testDBOnce.Do(func() {
		db, err := sql.Open("postgres", dsn)
		if err != nil {
			testDBErr = err
			return
		}

		db.SetMaxOpenConns(16)
		db.SetMaxIdleConns(16)
		db.SetConnMaxLifetime(5 * time.Minute)

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := db.PingContext(ctx); err != nil {
			testDBErr = fmt.Errorf("ping database: %w", err)
			return
		}
		if err := applyMigrations(ctx, db); err != nil {
			testDBErr = fmt.Errorf("apply migrations: %w", err)
			return
		}

		testDB = db
	})

	if testDBErr != nil {
		t.Fatalf("test database: %v", testDBErr)
	}

	return testDB
}

// applyMigrations применяет migrations/*.sql один раз на процесс.
// Advisory lock защищает от параллельного применения из другого процесса.
func applyMigrations(ctx context.Context, db *sql.DB) error {
	files, err := filepath.Glob("../../migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(files)
	if len(files) == 0 {
		return fmt.Errorf("no migrations found in ../../migrations")
	}

	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	// Пользовательская блокировка, которую приложение может использовать для координации параллельных процессов.
	// pg_advisory_lock — блокирующая функция. Если блокировка уже занята, PostgreSQL будет ждать её освобождения.
	if _, err := conn.ExecContext(ctx, fmt.Sprintf("SELECT pg_advisory_lock(%d)", migrationLockKey)); err != nil {
		return err
	}
	// Когда функция завершится, Go выполнит снятие блокировки.
	defer conn.ExecContext(context.Background(), fmt.Sprintf("SELECT pg_advisory_unlock(%d)", migrationLockKey))

	for _, path := range files {
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if _, err := conn.ExecContext(ctx, string(body)); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}

	return nil
}

// createWallet создаёт изолированный кошелёк и удаляет его после теста.
func createWallet(t *testing.T, db *sql.DB, balance int64) string {
	// При ошибке тестовый фреймворк не упадет, а укажет на место вызова
	t.Helper()

	id := uuid.NewString()
	_, err := db.ExecContext(
		context.Background(),
		"INSERT INTO wallets (id, balance) VALUES ($1, $2)",
		id,
		balance,
	)
	if err != nil {
		t.Fatalf("insert wallet: %v", err)
	}

	// Подобно defer
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), "DELETE FROM wallets WHERE id = $1", id)
	})

	return id
}

func currentBalance(t *testing.T, db *sql.DB, id string) int64 {
	t.Helper()

	var balance int64
	err := db.QueryRowContext(
		context.Background(),
		"SELECT balance FROM wallets WHERE id = $1",
		id,
	).Scan(&balance)
	if err != nil {
		t.Fatalf("select balance: %v", err)
	}

	return balance
}

// newTestServer собирает полный стек (repository -> service -> handler).
func newTestServer(t *testing.T, db *sql.DB) *httptest.Server {
	t.Helper()

	repo := repository.NewWalletRepository(db)
	svc := service.NewWalletService(repo)

	srv := httptest.NewServer(handler.NewHandler(svc).Routes())
	t.Cleanup(srv.Close)

	return srv
}

// apiResponse повторяет единый контракт ответов Wallet API.
type apiResponse struct {
	Data struct {
		WalletID string `json:"walletId"`
		Balance  int64  `json:"balance"`
	} `json:"data"`

	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func changeBalanceBody(walletID, operationType string, amount int64) string {
	return fmt.Sprintf(
		`{"walletId":%q,"operationType":%q,"amount":%d}`,
		walletID,
		operationType,
		amount,
	)
}

func doJSON(t *testing.T, client *http.Client, method, url, body string) (int, apiResponse) {
	t.Helper()

	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}

	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer resp.Body.Close()

	var got apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode response (status %d): %v", resp.StatusCode, err)
	}

	return resp.StatusCode, got
}
