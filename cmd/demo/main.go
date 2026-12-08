package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-payment-processing-engine/internal/ledger"
)

func main() {
	book := ledger.New(map[string]int64{"buyer": 100, "seller": 0})
	if err := book.Transfer(ledger.Transfer{Key: "demo-1", From: "buyer", To: "seller", Amount: 25}); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("buyer=%d seller=%d\n", book.Balance("buyer"), book.Balance("seller"))
}
