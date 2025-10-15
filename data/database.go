package data

import (
	"time"

	"github.com/shopspring/decimal"
)

type Transaction struct {
	Time     time.Time
	PartyAcc string
	Value    decimal.Decimal
}

type TransactionDatabase interface {
	Get(key string) []Transaction
	Add(key string, value Transaction)
}

type inMemoryDB struct {
	data map[string][]Transaction
}

func NewInMemoryDB() TransactionDatabase {
	return &inMemoryDB{
		data: map[string][]Transaction{},
	}
}

func (db *inMemoryDB) Get(key string) []Transaction {
	row, ok := db.data[key]
	if !ok {
		return []Transaction{}
	}
	return row
}

func (db *inMemoryDB) Add(key string, value Transaction) {
	row, ok := db.data[key]
	if !ok {
		db.data[key] = []Transaction{value}
		return
	}
	db.data[key] = append(row, value)
}
