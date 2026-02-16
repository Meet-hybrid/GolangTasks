package main

import (
	"fmt"
)

// Exercise 4.20: Tax Calculator
// Calculates total tax for citizens based on earnings
// Different rates for earnings above/below $30,000

func tax_calculator() {
	fmt.Println("=== Tax Calculator ===")
	fmt.Println()

	const threshold = 30000.0
	const lowRate = 0.15    // 15% for earnings <= $30,000
	const highRate = 0.20   // 20% for earnings > $30,000

	for i := 1; i <= 3; i++ {
		var name string
		var earnings float64

		fmt.Printf("Citizen %d:\n", i)
		fmt.Print("Enter name: ")
		fmt.Scan(&name)

		fmt.Print("Enter total earnings: $")
		fmt.Scan(&earnings)

		var tax float64
		if earnings <= threshold {
			tax = earnings * lowRate
		} else {
			// First $30,000 at lower rate, remainder at higher rate
			tax = (threshold * lowRate) + ((earnings - threshold) * highRate)
		}

		fmt.Printf("%s's tax: $%.2f\n", name, tax)
		fmt.Printf("Effective rate: %.2f%%\n\n", (tax/earnings)*100)
	}

	fmt.Println("Tax calculation complete.")
}
