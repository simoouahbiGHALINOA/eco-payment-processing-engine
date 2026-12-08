package ledger

import (
	"errors"
	"math"
	"sync"
)

var (
	ErrInvalidTransfer     = errors.New("transfer requires distinct accounts, a key, and a positive amount")
	ErrInsufficientFunds   = errors.New("insufficient funds")
	ErrIdempotencyConflict = errors.New("idempotency key was already used for a different transfer")
	ErrBalanceOverflow     = errors.New("destination balance would overflow")
)

type Transfer struct {
	Key    string
	From   string
	To     string
	Amount int64
}

type Ledger struct {
	mu        sync.Mutex
	balances  map[string]int64
	transfers map[string]Transfer
}

func New(initial map[string]int64) *Ledger {
	balances := make(map[string]int64, len(initial))
	for account, balance := range initial {
		balances[account] = balance
	}
	return &Ledger{balances: balances, transfers: make(map[string]Transfer)}
}

func (l *Ledger) Transfer(request Transfer) error {
	if request.Key == "" || request.From == "" || request.To == "" ||
		request.From == request.To || request.Amount <= 0 {
		return ErrInvalidTransfer
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if prior, exists := l.transfers[request.Key]; exists {
		if prior != request {
			return ErrIdempotencyConflict
		}
		return nil
	}
	if l.balances[request.From] < request.Amount {
		return ErrInsufficientFunds
	}
	if l.balances[request.To] > math.MaxInt64-request.Amount {
		return ErrBalanceOverflow
	}
	l.balances[request.From] -= request.Amount
	l.balances[request.To] += request.Amount
	l.transfers[request.Key] = request
	return nil
}

func (l *Ledger) Balance(account string) int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.balances[account]
}
