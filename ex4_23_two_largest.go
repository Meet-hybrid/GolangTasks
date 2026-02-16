package main

import (
	"fmt"
	"math"
)

// Exercise 4.23: Find the Two Largest Numbers
// Finds the two largest values among 10 entered integers

func two_largest() {
	fmt.Println("=== Find the Two Largest Numbers ===")
	fmt.Println("Enter 10 integers:")
	fmt.Println()

	largest := math.MinInt
	secondLargest := math.MinInt

	for i := 1; i <= 10; i++ {
		var number int
		fmt.Printf("Enter integer %d: ", i)
		fmt.Scan(&number)

		if number > largest {
			secondLargest = largest
			largest = number
		} else if number > secondLargest {
			secondLargest = number
		}
	}

	fmt.Printf("\nThe largest number is: %d\n", largest)
	fmt.Printf("The second largest number is: %d\n", secondLargest)
}
