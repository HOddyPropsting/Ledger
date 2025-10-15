package api_test

import (
	"bytes"
	"io"
	"ledger/api"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateTransactionHandler(t *testing.T) {
	var jsonStr = []byte(`{"FromAccountID":"1","ToAccountID":"2","Amount":"1.2"}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/1/transaction",
		bytes.NewReader(jsonStr))
	req.SetPathValue("accountID", "1")
	w := httptest.NewRecorder()
	w.Header().Set("Content-Type", "application/json")
	handler := api.NewLedgerHandler()
	handler.CreateTransaction(w, req)
	res := w.Result()
	if res.StatusCode != http.StatusOK {
		t.Errorf("expected status %v, got %v", http.StatusOK, res.StatusCode)
	}
}

func TestCreateTransactionHandlerNoMatchingAcc(t *testing.T) {
	var jsonStr = []byte(`{"FromAccountID":"2","ToAccountID":"1","Amount":"1.2"}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/1/transaction",
		bytes.NewReader(jsonStr))
	req.SetPathValue("accountID", "1")
	w := httptest.NewRecorder()
	w.Header().Set("Content-Type", "application/json")
	handler := api.NewLedgerHandler()
	handler.CreateTransaction(w, req)
	res := w.Result()
	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status %v, got %v", http.StatusOK, res.StatusCode)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Errorf("expected error to be nil got %v", err)
	}
	if !strings.Contains(string(data), "Error: Account IDs don't match: exepcted 1, got 2") {
		t.Errorf("expected %v got %v", "Error: Account IDs don't match: exepcted 1, got 2", string(data))
	}
}

func TestCreateTransactionHandlerSameAccount(t *testing.T) {
	var jsonStr = []byte(`{"FromAccountID":"2","ToAccountID":"2","Amount":"1.2"}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/2/transaction",
		bytes.NewReader(jsonStr))
	req.SetPathValue("accountID", "2")
	w := httptest.NewRecorder()
	w.Header().Set("Content-Type", "application/json")
	handler := api.NewLedgerHandler()
	handler.CreateTransaction(w, req)
	res := w.Result()
	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status %v, got %v", http.StatusOK, res.StatusCode)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Errorf("expected error to be nil got %v", err)
	}
	if !strings.Contains(string(data), "Error: Cannot transfer to same account") {
		t.Errorf("expected %v got %v", "Error: Cannot transfer to same account", string(data))
	}
}

func TestCreateTransactionHandlerNegativeAmount(t *testing.T) {
	var jsonStr = []byte(`{"FromAccountID":"1","ToAccountID":"2","Amount":"-1.2"}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/1/transaction",
		bytes.NewReader(jsonStr))
	req.SetPathValue("accountID", "1")
	w := httptest.NewRecorder()
	w.Header().Set("Content-Type", "application/json")
	handler := api.NewLedgerHandler()
	handler.CreateTransaction(w, req)
	res := w.Result()
	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("expected status %v, got %v", http.StatusOK, res.StatusCode)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Errorf("expected error to be nil got %v", err)
	}
	if !strings.Contains(string(data), "Error: Cannot Transfer negative amount") {
		t.Errorf("expected %v got %v", "Error: Cannot Transfer negative amount", string(data))
	}
}
