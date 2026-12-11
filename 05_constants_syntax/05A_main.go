package main

import (
	"fmt"
	"strings"
)

// Permission represents a set of access flags using a single byte (8 bits)
type Permission uint8

const (
	// 1 << iota shifts the bit '1' to the left by 'iota' positions:
	// iota = 0 -> 1 << 0 -> 0000 0001 (1)
	PermRead Permission = 1 << iota

	// iota = 1 -> 1 << 1 -> 0000 0010 (2)
	PermWrite

	// iota = 2 -> 1 << 2 -> 0000 0100 (4)
	PermExecute

	// iota = 3 -> 1 << 3 -> 0000 1000 (8)
	PermDelete

	// Composite permissions combining multiple flags using bitwise OR (|)
	PermViewer = PermRead
	PermEditor = PermRead | PermWrite
	PermAdmin  = PermRead | PermWrite | PermExecute | PermDelete
)

// Has checks if a user's permission set includes a specific required permission
func (p Permission) Has(flag Permission) bool {
	return p&flag != 0
}

// String implements the fmt.Stringer interface for clean, human-readable output
func (p Permission) String() string {
	if p == 0 {
		return "None"
	}

	var active []string
	if p.Has(PermRead) {
		active = append(active, "Read")
	}
	if p.Has(PermWrite) {
		active = append(active, "Write")
	}
	if p.Has(PermExecute) {
		active = append(active, "Execute")
	}
	if p.Has(PermDelete) {
		active = append(active, "Delete")
	}

	return strings.Join(active, " | ")
}

func main() {
	// 1. Assign a custom combination of permissions using bitwise OR (|)
	userAccess := PermRead | PermExecute

	fmt.Printf("User Access: %s (Binary: %04b)\n", userAccess, userAccess)
	fmt.Println("Can Read?   ", userAccess.Has(PermRead))
	fmt.Println("Can Write?  ", userAccess.Has(PermWrite))
	fmt.Println("Can Execute?", userAccess.Has(PermExecute))

	fmt.Println("---")

	// 2. Use a pre-defined role
	adminAccess := PermAdmin
	fmt.Printf("Admin Access: %s (Binary: %04b)\n", adminAccess, adminAccess)

	// 3. Revoke a specific permission using bitwise AND NOT (&^)
	adminAccess = adminAccess &^ PermDelete
	fmt.Printf("Demoted Admin: %s (Binary: %04b)\n", adminAccess, adminAccess)
}
