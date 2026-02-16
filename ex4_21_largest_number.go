package main

import (
	"fmt"
	"math"
)

// Exercise 4.21: Find the Largest Number
// Inputs 10 integers and determines the largest

func largest_number() {
	fmt.Println("=== Find the Largest Number ===")
	fmt.Println("Enter 10 integers:")
	fmt.Println()

	largest := math.MinInt

	for i := 1; i <= 10; i++ {
		var number int
		fmt.Printf("Enter integer %d: ", i)
		fmt.Scan(&number)

		if number > largest {
			largest = number
		}
	}

	fmt.Printf("\nThe largest number is: %d\n", largest)
}
