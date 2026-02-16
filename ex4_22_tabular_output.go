package main

import (
	"fmt"
)

// Exercise 4.22: Tabular Output
// Prints a table of values (N, N², N³, N⁴) for numbers 1-5

func tabular_output() {
	fmt.Println("=== Tabular Output ===")
	fmt.Println()

	fmt.Printf("%-5s %-8s %-10s %-12s\n", "N", "N²", "N³", "N⁴")
	fmt.Println("------------------------------------------")

	for n := 1; n <= 5; n++ {
		n2 := n * n
		n3 := n * n * n
		n4 := n * n * n * n

		fmt.Printf("%-5d %-8d %-10d %-12d\n", n, n2, n3, n4)
	}
}
