package main

import (
	"fmt"
)

// Exercise 4.18: Credit Limit Calculator
// Determines if customers have exceeded their credit limits

func credit_limit() {
	fmt.Println("=== Credit Limit Calculator ===")
	fmt.Println("Enter -1 for account number to quit")
	fmt.Println()

	for {
		var accountNumber int
		fmt.Print("Enter account number: ")
		fmt.Scan(&accountNumber)

		if accountNumber == -1 {
			break
		}

		var beginningBalance, totalCharges, totalCredits, creditLimit float64

		fmt.Print("Enter beginning balance: $")
		fmt.Scan(&beginningBalance)

		fmt.Print("Enter total charges: $")
		fmt.Scan(&totalCharges)

		fmt.Print("Enter total credits: $")
		fmt.Scan(&totalCredits)

		fmt.Print("Enter credit limit: $")
		fmt.Scan(&creditLimit)

		newBalance := beginningBalance + totalCharges - totalCredits

		fmt.Printf("\nAccount: %d\n", accountNumber)
		fmt.Printf("Credit limit: $%.2f\n", creditLimit)
		fmt.Printf("New balance: $%.2f\n", newBalance)

		if newBalance > creditLimit {
			fmt.Printf("*** Credit limit exceeded by $%.2f ***\n", newBalance-creditLimit)
		} else {
			fmt.Println("Account is within credit limit")
		}
		fmt.Println()
	}

	fmt.Println("Program terminated.")
}
