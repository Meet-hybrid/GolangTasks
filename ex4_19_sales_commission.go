package main

import (
	"fmt"
)

// Exercise 4.19: Sales Commission Calculator
// Calculates weekly earnings: $200 base + 9% of gross sales

func sales_commission() {
	fmt.Println("=== Sales Commission Calculator ===")
	fmt.Println("Enter -1 to quit")
	fmt.Println()

	const baseSalary = 200.0
	const commissionRate = 0.09

	for {
		var grossSales float64
		fmt.Print("Enter gross sales for the week: $")
		fmt.Scan(&grossSales)

		if grossSales < 0 {
			break
		}

		commission := grossSales * commissionRate
		totalEarnings := baseSalary + commission

		fmt.Printf("\nBase salary: $%.2f\n", baseSalary)
		fmt.Printf("Commission (9%%): $%.2f\n", commission)
		fmt.Printf("Total earnings: $%.2f\n\n", totalEarnings)
	}

	fmt.Println("Program terminated.")
}
