package service

import (
	"ledger/data"
	"time"

	"github.com/shopspring/decimal"
)

// Simple Ledger server
type LedgerService interface {
	// Sums the transactions created to get the balance
	GetBalance(acc string) decimal.Decimal
	// Gets a list of created transactions
	GetTransactions(acc string) []data.Transaction
	// Creates a transaction, moving money from the crAcc into the drAcc, moves val amount
	CreateTransaction(drAcc string, crAcc string, val decimal.Decimal)
}

// Providing a now func type allows mocking of time in tests
type Now func() time.Time

type service struct {
	db      data.TransactionDatabase
	nowFunc Now
}

// Creates a new ledger
func NewLedger(nowFunc Now) service {
	return service{
		db:      data.NewInMemoryDB(),
		nowFunc: nowFunc,
	}
}

func (l service) GetBalance(acc string) decimal.Decimal {
	transactions := l.db.Get(acc)
	total := decimal.Zero
	for _, t := range transactions {
		total = total.Add(t.Value)
	}
	return total
}

func (l service) GetTransactions(acc string) []data.Transaction {
	return l.db.Get(acc)
}

func (l service) CreateTransaction(drAcc string, crAcc string, val decimal.Decimal) {
	transactionTime := l.nowFunc()
	l.db.Add(drAcc, data.Transaction{
		Time:     transactionTime,
		PartyAcc: crAcc,
		Value:    val,
	})
	l.db.Add(crAcc, data.Transaction{
		Time:     transactionTime,
		PartyAcc: drAcc,
		Value:    val.Neg(),
	})
}
