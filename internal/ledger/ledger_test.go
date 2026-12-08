package ledger

import (
	"errors"
	"math"
	"testing"
)

func TestTransferIsIdempotent(t *testing.T) {
	book := New(map[string]int64{"buyer": 100, "seller": 0})
	request := Transfer{Key: "order-1", From: "buyer", To: "seller", Amount: 35}
	if err := book.Transfer(request); err != nil {
		t.Fatal(err)
	}
	if err := book.Transfer(request); err != nil {
		t.Fatal(err)
	}
	if book.Balance("buyer") != 65 || book.Balance("seller") != 35 {
		t.Fatalf("unexpected balances: buyer=%d seller=%d", book.Balance("buyer"), book.Balance("seller"))
	}
}

func TestTransferRejectsInsufficientFundsAndKeyReuse(t *testing.T) {
	book := New(map[string]int64{"buyer": 10})
	request := Transfer{Key: "order-1", From: "buyer", To: "seller", Amount: 11}
	if err := book.Transfer(request); !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("Transfer() error = %v, want insufficient funds", err)
	}
	request.Amount = 5
	if err := book.Transfer(request); err != nil {
		t.Fatal(err)
	}
	request.Amount = 6
	if err := book.Transfer(request); !errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("Transfer() error = %v, want idempotency conflict", err)
	}
}

func TestTransferRejectsDestinationOverflow(t *testing.T) {
	book := New(map[string]int64{"buyer": 1, "seller": math.MaxInt64})
	request := Transfer{Key: "overflow", From: "buyer", To: "seller", Amount: 1}
	if err := book.Transfer(request); !errors.Is(err, ErrBalanceOverflow) {
		t.Fatalf("Transfer() error = %v, want balance overflow", err)
	}
}
