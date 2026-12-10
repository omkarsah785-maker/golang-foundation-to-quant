package main

import "fmt"

// divide returns both the quotient and the remainder of an integer division.
func divide(dividend int, divisor int) (int, int) {
	quotient := dividend / divisor
	remainder := dividend % divisor
	return quotient, remainder
}

func main() {
	// Task: Divide 17 by 5 and retrieve ONLY the remainder.
	// The blank identifier (_) safely discards the quotient to avoid a compile-time error.
	_, remainder := divide(17, 5)

	fmt.Println("Remainder is:", remainder) // Output: 2
}
