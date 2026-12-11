package main

import "fmt"

func main() {
	// 1. Declaring Boolean variables
	var isLoggedIn bool = true
	hasValidToken := false // Short variable declaration
	var isGuest bool       // Default (zero) value of a bool is always false

	fmt.Printf("Default value of isGuest: %v (Type: %T)\n\n", isGuest, isGuest)

	// 2. Logical Operators: AND (&&), OR (||), NOT (!)
	canAccessDashboard := isLoggedIn && hasValidToken // Both must be true -> false
	canViewPublicPage := isLoggedIn || isGuest        // At least one must be true -> true
	isNotLoggedIn := !isLoggedIn                      // Inverts the boolean value -> false

	fmt.Println("Can Access Dashboard (&&):", canAccessDashboard)
	fmt.Println("Can View Public Page (||):", canViewPublicPage)
	fmt.Println("Is Not Logged In (!):     ", isNotLoggedIn)
	fmt.Println("---")

	// 3. Conditional Decision Flow (with short-circuit evaluation)
	if isLoggedIn && (hasValidToken || isGuest) {
		fmt.Println("Status: Full or Guest Access Granted")
	} else if isLoggedIn && !hasValidToken {
		fmt.Println("Status: Token Expired - Please Refresh")
	} else {
		fmt.Println("Status: Redirecting to Login")
	}
}
