package main

import (
	"fmt"
)

// Exercise 4.24: Validating User Input
// Validates inputs; keeps looping until correct value (1 or 2) is provided

func validate_input() {
	fmt.Println("=== Student Result Analysis with Input Validation ===")
	fmt.Println()

	passes := 0
	failures := 0
	studentCount := 0

	for studentCount < 10 {
		var result int
		fmt.Printf("Enter result for student %d (1=pass, 2=fail): ", studentCount+1)
		fmt.Scan(&result)

		if result != 1 && result != 2 {
			fmt.Println("Invalid input! Please enter 1 for pass or 2 for fail.")
			continue
		}

		if result == 1 {
			passes++
		} else {
			failures++
		}
		studentCount++
	}

	fmt.Println("\n=== Results ===")
	fmt.Printf("Passed: %d\n", passes)
	fmt.Printf("Failed: %d\n", failures)

	if passes > 8 {
		fmt.Println("Bonus to instructor!")
	}
}
