package integration

import (
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

type requestResult struct {
	status int
	err    error
}

// runConcurrent одновременно отправляет n POST-запросов и возвращает результаты в порядке индексов.
func runConcurrent(
	client *http.Client,
	url string,
	n int,
	bodyFor func(i int) string,
) []requestResult {
	results := make([]requestResult, n)
	start := make(chan struct{})

	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			// Блокирует горутину, пока канал не будет закрыт или в него не поступит значение
			<-start

			req, err := http.NewRequest(
				http.MethodPost,
				url,
				strings.NewReader(bodyFor(idx)),
			)
			if err != nil {
				results[idx].err = err
				return
			}
			req.Header.Set("Content-Type", "application/json")

			resp, err := client.Do(req)
			if err != nil {
				results[idx].err = err
				return
			}
			defer resp.Body.Close()

			_, _ = io.Copy(io.Discard, resp.Body)
			results[idx].status = resp.StatusCode
		}(i)
	}

	// Одновременно отпускаем все горутины, так как закрытие канала разблокирует все горутины, ожидающие чтения из него
	// Паттерн, который называют broadcast через закрытие канала
	close(start)
	wg.Wait()

	return results
}

func TestConcurrentDeposits(t *testing.T) {
	db := openTestDB(t)
	srv := newTestServer(t, db)
	client := &http.Client{Timeout: 30 * time.Second}

	id := createWallet(t, db, 0)

	const operations = 1000
	results := runConcurrent(client, srv.URL+"/api/v1/wallet", operations, func(int) string {
		return changeBalanceBody(id, "DEPOSIT", 1)
	})

	ok := 0
	for i, result := range results {
		if result.err != nil {
			t.Errorf("request %d: %v", i, result.err)
			continue
		}
		if result.status != http.StatusOK {
			t.Errorf("request %d: status = %d, want 200", i, result.status)
			continue
		}
		ok++
	}

	if ok != operations {
		t.Fatalf("successful requests = %d, want %d", ok, operations)
	}
	if balance := currentBalance(t, db, id); balance != operations {
		t.Fatalf("balance = %d, want %d", balance, operations)
	}
}

func TestConcurrentWithdrawInsufficient(t *testing.T) {
	db := openTestDB(t)
	srv := newTestServer(t, db)
	client := &http.Client{Timeout: 30 * time.Second}

	const (
		initialBalance = 100
		operations     = 200
	)

	id := createWallet(t, db, initialBalance)
	results := runConcurrent(client, srv.URL+"/api/v1/wallet", operations, func(int) string {
		return changeBalanceBody(id, "WITHDRAW", 1)
	})

	ok, conflict := 0, 0
	for i, result := range results {
		if result.err != nil {
			t.Errorf("request %d: %v", i, result.err)
			continue
		}

		switch result.status {
		case http.StatusOK:
			ok++
		case http.StatusConflict:
			conflict++
		default:
			t.Errorf("request %d: status = %d, want 200 or 409", i, result.status)
		}
	}

	if ok != initialBalance {
		t.Errorf("successful withdraws = %d, want %d", ok, initialBalance)
	}
	if conflict != operations-initialBalance {
		t.Errorf("conflicts = %d, want %d", conflict, operations-initialBalance)
	}
	if balance := currentBalance(t, db, id); balance != 0 {
		t.Fatalf("balance = %d, want 0", balance)
	}
}
