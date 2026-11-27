package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"uuid"

	"github.com/gmalka/walletTest/internal/errorcustom"
	"github.com/gmalka/walletTest/internal/models"
	"go.uber.org/mock/gomock"
)

func TestWalletHandler_UpdateBalance(t *testing.T) {
	id := uuid.New()
	depositBody := fmt.Sprintf(`{"valletId":%q,"operationType":"DEPOSIT","amount":100}`, id.String())
	withdrawBody := fmt.Sprintf(`{"valletId":%q,"operationType":"WITHDRAW","amount":25}`, id.String())
	invalidOperation := errorcustom.InvalidOperationType.WithMsg("can't UpdateBalance").WithCode(http.StatusBadRequest)
	zeroAmount := errorcustom.ZeroAmount.WithMsg("can't UpdateBalance").WithCode(http.StatusBadRequest)
	notFound := errorcustom.ErrWalletNotFound.WithCode(http.StatusNotFound)
	insufficientFunds := errorcustom.NotEnoughtMoney.WithCode(http.StatusConflict)
	storageErr := errorcustom.DbError.WithCause(errors.New("database unavailable")).WithCode(http.StatusInternalServerError)

	tests := []struct {
		name        string
		body        string
		mockFunc    func(service *MockWallerService)
		wantStatus  int
		wantMessage string
	}{
		{
			name: "OK: deposit",
			body: depositBody,
			mockFunc: func(service *MockWallerService) {
				service.EXPECT().UpdateBalance(gomock.Any(), id, models.OperationDeposit, int64(100)).Return(nil)
			},
			wantStatus:  http.StatusOK,
			wantMessage: "OK",
		},
		{
			name: "OK: withdraw",
			body: withdrawBody,
			mockFunc: func(service *MockWallerService) {
				service.EXPECT().UpdateBalance(gomock.Any(), id, models.OperationWithdraw, int64(25)).Return(nil)
			},
			wantStatus:  http.StatusOK,
			wantMessage: "OK",
		},
		{
			name:        "ERROR: malformed JSON",
			body:        `{"valletId":`,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "Invalid request body",
		},
		{
			name:        "ERROR: invalid wallet ID",
			body:        `{"valletId":"invalid-uuid","operationType":"DEPOSIT","amount":100}`,
			wantStatus:  http.StatusBadRequest,
			wantMessage: "Invalid wallet ID",
		},
		{
			name: "ERROR: unknown operation",
			body: fmt.Sprintf(`{"valletId":%q,"operationType":"UNKNOWN","amount":100}`, id.String()),
			mockFunc: func(service *MockWallerService) {
				service.EXPECT().UpdateBalance(gomock.Any(), id, models.Operation("UNKNOWN"), int64(100)).Return(invalidOperation)
			},
			wantStatus:  http.StatusBadRequest,
			wantMessage: "can't UpdateBalance: Invalid operation type",
		},
		{
			name: "ERROR: zero amount",
			body: fmt.Sprintf(`{"valletId":%q,"operationType":"DEPOSIT","amount":0}`, id.String()),
			mockFunc: func(service *MockWallerService) {
				service.EXPECT().UpdateBalance(gomock.Any(), id, models.OperationDeposit, int64(0)).Return(zeroAmount)
			},
			wantStatus:  http.StatusBadRequest,
			wantMessage: zeroAmount.Message(),
		},
		{
			name: "ERROR: wallet not found",
			body: withdrawBody,
			mockFunc: func(service *MockWallerService) {
				service.EXPECT().UpdateBalance(gomock.Any(), id, models.OperationWithdraw, int64(25)).Return(notFound)
			},
			wantStatus:  http.StatusNotFound,
			wantMessage: notFound.Message(),
		},
		{
			name: "ERROR: insufficient funds",
			body: withdrawBody,
			mockFunc: func(service *MockWallerService) {
				service.EXPECT().UpdateBalance(gomock.Any(), id, models.OperationWithdraw, int64(25)).Return(insufficientFunds)
			},
			wantStatus:  http.StatusConflict,
			wantMessage: insufficientFunds.Message(),
		},
		{
			name: "ERROR: storage error",
			body: depositBody,
			mockFunc: func(service *MockWallerService) {
				service.EXPECT().UpdateBalance(gomock.Any(), id, models.OperationDeposit, int64(100)).Return(storageErr)
			},
			wantStatus:  http.StatusInternalServerError,
			wantMessage: "Internal server error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			service := NewMockWallerService(ctrl)
			if tt.mockFunc != nil {
				tt.mockFunc(service)
			}

			mux := http.NewServeMux()
			NewWalletHandler(service).RegisterRoutes(mux)
			request := httptest.NewRequest(http.MethodPost, "/api/v1/wallet", strings.NewReader(tt.body))
			request.Header.Set("Content-Type", "application/json")
			response := httptest.NewRecorder()

			mux.ServeHTTP(response, request)

			if response.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d, body = %s", response.Code, tt.wantStatus, response.Body.String())
			}
			assertMessage(t, response, tt.wantMessage)
		})
	}
}

func TestWalletHandler_GetBalance(t *testing.T) {
	id := uuid.New()
	notFound := errorcustom.ErrWalletNotFound.WithCode(http.StatusNotFound)
	tests := []struct {
		name        string
		walletID    string
		mockFunc    func(service *MockWallerService)
		wantStatus  int
		wantBalance int64
		wantMessage string
	}{
		{
			name:     "OK: balance",
			walletID: id.String(),
			mockFunc: func(service *MockWallerService) {
				service.EXPECT().GetBalance(gomock.Any(), id).Return(int64(125), nil)
			},
			wantStatus:  http.StatusOK,
			wantBalance: 125,
		},
		{
			name:     "OK: zero balance",
			walletID: id.String(),
			mockFunc: func(service *MockWallerService) {
				service.EXPECT().GetBalance(gomock.Any(), id).Return(int64(0), nil)
			},
			wantStatus: http.StatusOK,
		},
		{
			name:        "ERROR: invalid wallet ID",
			walletID:    "invalid-uuid",
			wantStatus:  http.StatusBadRequest,
			wantMessage: "Invalid wallet ID",
		},
		{
			name:     "ERROR: wallet not found",
			walletID: id.String(),
			mockFunc: func(service *MockWallerService) {
				service.EXPECT().GetBalance(gomock.Any(), id).Return(int64(0), notFound)
			},
			wantStatus:  http.StatusNotFound,
			wantMessage: notFound.Message(),
		},
		{
			name:     "ERROR: storage error",
			walletID: id.String(),
			mockFunc: func(service *MockWallerService) {
				service.EXPECT().GetBalance(gomock.Any(), id).Return(int64(0), errors.New("database unavailable"))
			},
			wantStatus:  http.StatusInternalServerError,
			wantMessage: "Internal server error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			service := NewMockWallerService(ctrl)
			if tt.mockFunc != nil {
				tt.mockFunc(service)
			}

			mux := http.NewServeMux()
			NewWalletHandler(service).RegisterRoutes(mux)
			request := httptest.NewRequest(http.MethodGet, "/api/v1/wallets/"+tt.walletID, nil)
			response := httptest.NewRecorder()

			mux.ServeHTTP(response, request)

			if response.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d, body = %s", response.Code, tt.wantStatus, response.Body.String())
			}
			if tt.wantMessage != "" {
				assertMessage(t, response, tt.wantMessage)
				return
			}

			balance := models.BalanceResponse{Balance: -1}
			if err := json.Unmarshal(response.Body.Bytes(), &balance); err != nil {
				t.Fatalf("decode balance: %v", err)
			}
			if balance.Balance != tt.wantBalance {
				t.Errorf("balance = %d, want %d", balance.Balance, tt.wantBalance)
			}
		})
	}
}

func assertMessage(t *testing.T, response *httptest.ResponseRecorder, want string) {
	t.Helper()
	var result models.MessageResponse
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode message response: %v", err)
	}
	if result.Message != want {
		t.Errorf("message = %q, want %q", result.Message, want)
	}
}
