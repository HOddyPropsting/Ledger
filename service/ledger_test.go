package service_test

import (
	"ledger/data"
	"ledger/service"
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

type mockTime struct {
	times []time.Time
	i     int
}

func (m *mockTime) Now() time.Time {
	m.i += 1
	if m.i == len(m.times) {
		m.i = len(m.times) - 1
		return m.times[m.i]
	}
	return m.times[m.i]
}

func NewMockTime(times ...time.Time) mockTime {
	return mockTime{
		times: times,
		i:     -1,
	}
}

type MockDB struct {
	db map[string][]data.Transaction
}

var (
	DECIMAL_1 = decimal.NewFromInt(1)
)

func testTransaction(t *testing.T, tr data.Transaction, ti time.Time, partyAcc string, value decimal.Decimal) {
	if tr.Time != ti {
		t.Errorf("incorrect time on transaction: expected %s got %s", ti, tr.Time)
	}
	if tr.PartyAcc != partyAcc {
		t.Errorf("incorrect party account on transaction: expected %s got %s", partyAcc, tr.PartyAcc)
	}
	if !tr.Value.Equal(value) {
		t.Errorf("incorrect value on transaction: expected %s got %s", value, tr.Value)
	}
}

func TestCreateTransaction(t *testing.T) {
	t1, _ := time.Parse(time.RFC3339, "2006-01-02T15:04:05Z07:00")
	mTime := NewMockTime(t1)
	s := service.NewLedger(mTime.Now)
	s.CreateTransaction("1", "2", DECIMAL_1)
	drTransaction := s.GetTransactions("1")
	if len(drTransaction) != 1 {
		t.Errorf("incorrect number of transactions: expected 1 got %v", len(drTransaction))
	}
	testTransaction(t, drTransaction[0], t1, "2", DECIMAL_1)
	crTransaction := s.GetTransactions("2")
	if len(crTransaction) != 1 {
		t.Errorf("incorrect number of transactions: expected 1 got %v", len(crTransaction))
	}
	testTransaction(t, crTransaction[0], t1, "1", DECIMAL_1.Neg())
}

func TestGetBalanceNoTransactions(t *testing.T) {
	t1, _ := time.Parse(time.RFC3339, "2006-01-02T15:04:05Z07:00")
	mTime := NewMockTime(t1)
	s := service.NewLedger(mTime.Now)
	bal := s.GetBalance("1")
	if !bal.Equal(decimal.Zero) {
		t.Errorf("get balance with no transactions returned non-zero balance: expected %v got %v", bal, decimal.Zero)
	}
}

func TestGetBalanceOneTransaction(t *testing.T) {
	t1, _ := time.Parse(time.RFC3339, "2006-01-02T15:04:05Z07:00")
	mTime := NewMockTime(t1)
	s := service.NewLedger(mTime.Now)
	s.CreateTransaction("1", "2", DECIMAL_1)
	bal := s.GetBalance("1")
	if !bal.Equal(DECIMAL_1) {
		t.Errorf("failed get balance with one transaction: expected %v got %v", bal, DECIMAL_1)
	}
}

func TestGetBalanceManyTransactions(t *testing.T) {
	t1, _ := time.Parse(time.RFC3339, "2006-01-02T15:04:05Z07:00")
	mTime := NewMockTime(t1)
	s := service.NewLedger(mTime.Now)
	s.CreateTransaction("1", "2", DECIMAL_1)
	s.CreateTransaction("1", "3", DECIMAL_1)
	s.CreateTransaction("1", "2", DECIMAL_1)
	bal := s.GetBalance("1")
	if !bal.Equal(decimal.NewFromInt(3)) {
		t.Errorf("failed get balance with one transaction: expected %v got %v", bal, decimal.NewFromInt(3))
	}
}
