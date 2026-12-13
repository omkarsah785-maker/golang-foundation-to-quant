package main

import "fmt"

func main() {
	// 1. Explicit declaration with default zero-value (false)
	var isOrderFilled bool

	// 2. Explicit and short (:=) boolean de06clarations
	var isMarketOpen bool = true
	hasEnoughMargin := true

	// 3. Comparison & logical operators (&&, ||, !)
	isPriceValid := 105.50 > 100.00
	canPlaceOrder := isMarketOpen && hasEnoughMargin && isPriceValid && !isOrderFilled

	fmt.Printf("Order Filled (zero-value): %t\n", isOrderFilled)
	fmt.Printf("Market Open: %t | Enough Margin: %t | Price Valid: %t\n",
		isMarketOpen, hasEnoughMargin, isPriceValid)
	fmt.Printf("Can Place Order: %t\n", canPlaceOrder)

	// 4. Go requires explicit bool expressions in conditions (0 or 1 is not allowed)
	if canPlaceOrder {
		fmt.Println("Action: Ready to execute order")
	} else {
		fmt.Println("Action: Hold order")
	}
}
