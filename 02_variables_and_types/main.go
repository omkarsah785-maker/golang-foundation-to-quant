package main

import "fmt"

func main() {
	// Way 1: Single variable declaration
	var uninitializedCount int   // Zero-value: 0
	var numberOfTimes int = 3    // Assigned value: 3

	// Way 2: Multiple variables in one line
	var var1, var2, var3, var4 int           // All zero-initialized to 0
	var num1, num2, num3, num4 int = 1, 2, 3, 4 // Assigned values 1, 2, 3, 4

	fmt.Println("Way 1 (Zero Value):", uninitializedCount)
	fmt.Println("Way 1 (Assigned):", numberOfTimes)
	fmt.Println("Way 2 (Multiple Zero Values):", var1, var2, var3, var4)
	fmt.Println("Way 2 (Multiple Assigned):", num1, num2, num3, num4)
}
