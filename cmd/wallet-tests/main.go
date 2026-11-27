package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"uuid"

	"github.com/gmalka/walletTest/internal/config"
	"github.com/gmalka/walletTest/internal/models"
	"github.com/gmalka/walletTest/internal/repository/postgres"
)

type walletOperationCheck struct {
	request         models.WalletRequest
	expectedStatus  int
	expectedBalance int64
}

var walletOperationChecks = []walletOperationCheck{
	{
		request:         models.WalletRequest{OperationType: "DEPOSIT", Amount: 100},
		expectedStatus:  http.StatusOK,
		expectedBalance: 100,
	},
	{
		request:         models.WalletRequest{OperationType: "DEPOSIT", Amount: 25},
		expectedStatus:  http.StatusOK,
		expectedBalance: 125,
	},
	{
		request:         models.WalletRequest{OperationType: "WITHDRAW", Amount: 40},
		expectedStatus:  http.StatusOK,
		expectedBalance: 85,
	},
	{
		request:         models.WalletRequest{OperationType: "WITHDRAW", Amount: 86},
		expectedStatus:  http.StatusConflict,
		expectedBalance: 85,
	},
	{
		request:         models.WalletRequest{OperationType: "DEPOSIT", Amount: 0},
		expectedStatus:  http.StatusBadRequest,
		expectedBalance: 85,
	},
	{
		request:         models.WalletRequest{OperationType: "WITHDRAW", Amount: -10},
		expectedStatus:  http.StatusBadRequest,
		expectedBalance: 85,
	},
	{
		request:         models.WalletRequest{OperationType: "UNKNOWN", Amount: 10},
		expectedStatus:  http.StatusBadRequest,
		expectedBalance: 85,
	},
	{
		request:         models.WalletRequest{OperationType: "WITHDRAW", Amount: 85},
		expectedStatus:  http.StatusOK,
		expectedBalance: 0,
	},
}

func main() {
	seedCountValue := os.Getenv("WALLET_TEST_SEED_COUNT")
	if seedCountValue == "" {
		seedCountValue = "0"
	}
	seedCount, err := strconv.ParseUint(seedCountValue, 10, 31)
	if err != nil {
		fmt.Fprintln(os.Stderr, "FAIL: WALLET_TEST_SEED_COUNT должен быть целым числом от 0 до 2147483647")
		os.Exit(1)
	}

	baseURL := strings.TrimRight(os.Getenv("WALLET_TEST_URL"), "/")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}

	if seedCount > 0 {
		if err := seedWallets(int(seedCount)); err != nil {
			fmt.Printf("FAIL: заполнение базы: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Добавлено %d случайных кошельков\n", seedCount)
	}

	fmt.Println("Обычные запросы")
	operationsErr := runWalletOperations(baseURL)
	if operationsErr != nil {
		fmt.Printf("FAIL: обычные запросы: %v\n", operationsErr)
	} else {
		fmt.Println("PASS: обычные запросы")
	}

	time.Sleep(time.Second)

	fmt.Println("Параллельный запуск нагрузки и конкурентного списания остатка")
	var loadErr, withdrawalsErr error
	var scenarios sync.WaitGroup
	scenarios.Go(func() {
		loadErr = runSingleWalletLoad(baseURL)
	})
	scenarios.Go(func() {
		withdrawalsErr = runConcurrentWithdrawals(baseURL)
	})
	scenarios.Wait()

	if loadErr != nil {
		fmt.Printf("FAIL: нагрузка: %v\n", loadErr)
	} else {
		fmt.Println("PASS: нагрузка на один кошелёк")
	}

	if withdrawalsErr != nil {
		fmt.Printf("FAIL: конкурентное списание остатка: %v\n", withdrawalsErr)
	} else {
		fmt.Println("PASS: конкурентное списание остатка")
	}

	if operationsErr != nil || loadErr != nil || withdrawalsErr != nil {
		os.Exit(1)
	}
}

func seedWallets(count int) error {
	cfg, err := config.Postgres()
	if err != nil {
		return err
	}

	ctx := context.Background()
	db, err := postgres.NewPostgresConnection(ctx, cfg)
	if err != nil {
		return err
	}
	defer db.Close()

	_, err = db.ExecContext(ctx, `
		INSERT INTO wallets (id, balance)
		SELECT gen_random_uuid(), floor(random() * 1000000)::bigint
		FROM generate_series(1, $1::integer)
	`, count)
	return err
}

func runWalletOperations(baseURL string) error {
	client := &http.Client{Timeout: 10 * time.Second}
	id := uuid.New().String()
	postURL := baseURL + "/api/v1/wallet"
	balanceURL := baseURL + "/api/v1/wallets/" + id

	response, err := client.Get(balanceURL)
	if err != nil {
		return fmt.Errorf("получение баланса нового кошелька: %w", err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		return fmt.Errorf("новый кошелёк: HTTP %d, ожидался 404", response.StatusCode)
	}

	for _, step := range walletOperationChecks {
		request := step.request
		request.WalletID = id
		body, err := json.Marshal(request)
		if err != nil {
			return fmt.Errorf("кодирование запроса: %w", err)
		}
		response, err := client.Post(postURL, "application/json", bytes.NewReader(body))
		if err != nil {
			return fmt.Errorf("%s %d: %w", request.OperationType, request.Amount, err)
		}
		response.Body.Close()
		if response.StatusCode != step.expectedStatus {
			return fmt.Errorf("%s %d: HTTP %d, ожидался %d",
				request.OperationType, request.Amount, response.StatusCode, step.expectedStatus)
		}

		response, err = client.Get(balanceURL)
		if err != nil {
			return fmt.Errorf("получение баланса: %w", err)
		}
		bodyBalance := models.BalanceResponse{Balance: -1}
		decodeErr := json.NewDecoder(response.Body).Decode(&bodyBalance)
		response.Body.Close()
		if response.StatusCode != http.StatusOK {
			return fmt.Errorf("получение баланса: HTTP %d, ожидался 200", response.StatusCode)
		}
		if decodeErr != nil {
			return fmt.Errorf("чтение баланса: %w", decodeErr)
		}
		if bodyBalance.Balance != step.expectedBalance {
			return fmt.Errorf("после %s %d баланс %d, ожидался %d",
				request.OperationType, request.Amount, bodyBalance.Balance, step.expectedBalance)
		}
		fmt.Printf("%s %d → HTTP %d, баланс %d\n",
			request.OperationType, request.Amount, step.expectedStatus, step.expectedBalance)
	}
	return nil
}

func runSingleWalletLoad(baseURL string) error {
	const (
		targetRPS       = 1800
		minRPS          = 1000
		loadDuration    = time.Minute
		requestCount    = targetRPS * int(loadDuration/time.Second)
		maxConnections  = 128
		withdrawEvery   = 90
		expectedBalance = 1 + requestCount - requestCount/withdrawEvery
	)
	client := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			Proxy:               http.ProxyFromEnvironment,
			MaxConnsPerHost:     maxConnections,
			MaxIdleConns:        maxConnections,
			MaxIdleConnsPerHost: maxConnections,
		},
	}
	defer client.CloseIdleConnections()

	id := uuid.New().String()
	postURL := baseURL + "/api/v1/wallet"
	depositBody, err := json.Marshal(models.WalletRequest{WalletID: id, OperationType: "DEPOSIT", Amount: 1})
	if err != nil {
		return fmt.Errorf("кодирование пополнения: %w", err)
	}
	withdrawBody, err := json.Marshal(models.WalletRequest{WalletID: id, OperationType: "WITHDRAW", Amount: int64(expectedBalance + 1)})
	if err != nil {
		return fmt.Errorf("кодирование списания: %w", err)
	}
	response, err := client.Post(postURL, "application/json", bytes.NewReader(depositBody))
	if err != nil {
		return fmt.Errorf("создание кошелька для нагрузки: %w", err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("создание кошелька для нагрузки: HTTP %d, ожидался 200", response.StatusCode)
	}

	limit := make(chan struct{}, maxConnections)
	statuses := make([]int, requestCount)
	var pending sync.WaitGroup
	var firstNetworkError sync.Once
	started := time.Now()
	for index := range requestCount {
		if index%10 == 0 {
			scheduled := started.Add(time.Duration(index) * time.Second / targetRPS)
			time.Sleep(time.Until(scheduled))
		}
		body := depositBody
		if (index+1)%withdrawEvery == 0 {
			body = withdrawBody
		}
		limit <- struct{}{}
		pending.Go(func() {
			defer func() { <-limit }()
			response, err := client.Post(postURL, "application/json", bytes.NewReader(body))
			if err != nil {
				firstNetworkError.Do(func() { fmt.Printf("Первая ошибка запроса: %v\n", err) })
				return
			}
			defer response.Body.Close()
			if _, err := io.Copy(io.Discard, response.Body); err != nil {
				firstNetworkError.Do(func() { fmt.Printf("Первая ошибка чтения ответа: %v\n", err) })
				return
			}
			statuses[index] = response.StatusCode
		})
	}
	pending.Wait()
	elapsed := time.Since(started)

	counts := make(map[int]int)
	var statusErr error
	for index, status := range statuses {
		counts[status]++
		expectedStatus := http.StatusOK
		if (index+1)%withdrawEvery == 0 {
			expectedStatus = http.StatusConflict
		}
		if status != expectedStatus && statusErr == nil {
			statusErr = fmt.Errorf("запрос %d: HTTP %d, ожидался %d", index+1, status, expectedStatus)
		}
	}
	rps := float64(requestCount-counts[0]) / elapsed.Seconds()
	fmt.Printf("Кошелёк %s, запросов %d, целевой RPS %d, минимальный RPS %d, фактический RPS %.1f, ответы по статусам %v, без ответа %d\n",
		id, requestCount, targetRPS, minRPS, rps, counts, counts[0])

	response, err = client.Get(baseURL + "/api/v1/wallets/" + id)
	if err != nil {
		return fmt.Errorf("получение итогового баланса: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("получение итогового баланса: HTTP %d, ожидался 200", response.StatusCode)
	}
	var balance models.BalanceResponse
	if err := json.NewDecoder(response.Body).Decode(&balance); err != nil {
		return fmt.Errorf("чтение итогового баланса: %w", err)
	}
	fmt.Printf("Итоговый баланс кошелька %s — %d\n", id, balance.Balance)

	if statusErr != nil {
		return statusErr
	}
	if rps < minRPS {
		return fmt.Errorf("фактический RPS %.1f, ожидалось не меньше %d", rps, minRPS)
	}
	if balance.Balance != int64(expectedBalance) {
		return fmt.Errorf("итоговый баланс %d, ожидался %d", balance.Balance, expectedBalance)
	}
	return nil
}

func runConcurrentWithdrawals(baseURL string) error {
	const (
		initialBalance = 100
		requestCount   = 200
	)
	client := &http.Client{Timeout: 10 * time.Second}
	id := uuid.New().String()
	postURL := baseURL + "/api/v1/wallet"
	depositBody, err := json.Marshal(models.WalletRequest{WalletID: id, OperationType: "DEPOSIT", Amount: initialBalance})
	if err != nil {
		return fmt.Errorf("кодирование пополнения: %w", err)
	}
	withdrawBody, err := json.Marshal(models.WalletRequest{WalletID: id, OperationType: "WITHDRAW", Amount: 1})
	if err != nil {
		return fmt.Errorf("кодирование списания: %w", err)
	}

	response, err := client.Post(postURL, "application/json", bytes.NewReader(depositBody))
	if err != nil {
		return fmt.Errorf("создание кошелька: %w", err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("создание кошелька: HTTP %d, ожидался 200", response.StatusCode)
	}

	type withdrawalResult struct {
		status int
		err    error
	}
	start := make(chan struct{})
	results := make(chan withdrawalResult)
	for range requestCount {
		go func() {
			<-start
			response, err := client.Post(postURL, "application/json", bytes.NewReader(withdrawBody))
			if err != nil {
				results <- withdrawalResult{err: err}
				return
			}
			_, err = io.Copy(io.Discard, response.Body)
			response.Body.Close()
			results <- withdrawalResult{status: response.StatusCode, err: err}
		}()
	}
	close(start)

	counts := make(map[int]int)
	var firstErr error
	for range requestCount {
		result := <-results
		counts[result.status]++
		if result.err != nil && firstErr == nil {
			firstErr = result.err
		}
	}
	fmt.Printf("Кошелёк %s, списаний %d, ответы по статусам %v\n", id, requestCount, counts)
	if firstErr != nil {
		return fmt.Errorf("ошибка выполнения списания: %w", firstErr)
	}
	if counts[http.StatusOK] != initialBalance || counts[http.StatusConflict] != requestCount-initialBalance {
		return fmt.Errorf("ответы по статусам %v, ожидались %d ответов HTTP 200 и %d ответов HTTP 409",
			counts, initialBalance, requestCount-initialBalance)
	}

	response, err = client.Get(baseURL + "/api/v1/wallets/" + id)
	if err != nil {
		return fmt.Errorf("получение итогового баланса: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("получение итогового баланса: HTTP %d, ожидался 200", response.StatusCode)
	}
	balance := models.BalanceResponse{Balance: -1}
	if err := json.NewDecoder(response.Body).Decode(&balance); err != nil {
		return fmt.Errorf("чтение итогового баланса: %w", err)
	}
	fmt.Printf("Итоговый баланс кошелька %s — %d\n", id, balance.Balance)
	if balance.Balance != 0 {
		return fmt.Errorf("итоговый баланс %d, ожидался 0", balance.Balance)
	}
	return nil
}
