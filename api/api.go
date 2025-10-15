package api

import (
	"encoding/json"
	"fmt"
	"ledger/data"
	"ledger/service"
	"net/http"
	"time"

	"github.com/shopspring/decimal"
)

type Handler interface {
	RegisterHandler(*http.ServeMux)
	CreateTransaction(w http.ResponseWriter, r *http.Request)
	GetTransactions(w http.ResponseWriter, r *http.Request)
	GetBalance(w http.ResponseWriter, r *http.Request)
}

type ledgerHandler struct {
	l service.LedgerService
}

func NewLedgerHandler() Handler {
	return &ledgerHandler{
		l: service.NewLedger(time.Now),
	}
}

func (h *ledgerHandler) RegisterHandler(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/{accountID}", h.GetBalance)
	mux.HandleFunc("GET /v1/{accountID}/transaction", h.GetTransactions)
	mux.HandleFunc("POST /v1/{accountID}/transaction", h.CreateTransaction)
}

type BalanceResponse struct {
	AccountID string
	Balance   decimal.Decimal
}

func (h *ledgerHandler) GetBalance(w http.ResponseWriter, r *http.Request) {
	accID := r.PathValue("accountID")
	res, _ := json.Marshal(BalanceResponse{
		AccountID: accID,
		Balance:   h.l.GetBalance(accID),
	})

	w.Write(res)
}

type TransactionResponse struct {
	AccountID   string
	Transaction []data.Transaction
}

func (h *ledgerHandler) GetTransactions(w http.ResponseWriter, r *http.Request) {
	accID := r.PathValue("accountID")
	res, _ := json.Marshal(TransactionResponse{
		AccountID:   accID,
		Transaction: h.l.GetTransactions(accID),
	})

	w.Write(res)
}

type TransactionRequest struct {
	FromAccountID string
	ToAccountID   string
	Amount        decimal.Decimal
}

func (h *ledgerHandler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	accID := r.PathValue("accountID")
	tr := TransactionRequest{}
	err := json.NewDecoder(r.Body).Decode(&tr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if accID != tr.FromAccountID {
		http.Error(w, fmt.Sprintf("Error: Account IDs don't match: exepcted %s, got %s", accID, tr.FromAccountID), http.StatusBadRequest)
		return
	}
	if tr.Amount.LessThanOrEqual(decimal.Zero) {
		http.Error(w, "Error: Cannot Transfer negative amount", http.StatusBadRequest)
		return
	}
	if tr.FromAccountID == tr.ToAccountID {
		http.Error(w, "Error: Cannot transfer to same account", http.StatusBadRequest)
		return
	}

	h.l.CreateTransaction(tr.ToAccountID, tr.FromAccountID, tr.Amount)
}
