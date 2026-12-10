package main

import "fmt"

func main() {
	// Short variable declarations (:=) with automatic type inference
	ticker := "AAPL"
	quantity := 50
	executionPrice := 185.75
	isMarketOpen := true

	// Multiple short declarations on a single line
	exchange, currency := "NASDAQ", "USD"

	fmt.Printf("Stock: %s (%s) | Qty: %d | Price: %.2f %s | Open: %v\n",
		ticker, exchange, quantity, executionPrice, currency, isMarketOpen)
}
