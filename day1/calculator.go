package main

import (
	"fmt"
)

func Calculator() bool {
	var choice int
	fmt.Println("=== Go Calculator ===")
	fmt.Println("1) Add")
	fmt.Println("2) Subtract")
	fmt.Println("3) Multiply")
	fmt.Println("4) Divide")
	fmt.Println("5) Exit")
	fmt.Print("Choose: ")
	fmt.Scanln(&choice)

	if choice == 5 {
		fmt.Println("Exiting...")
		return false
	}

	var a, b float64

	switch choice {
	case 1:
		a, b = getNumbers()
		fmt.Println("Result =", a+b)
	case 2:
		a, b = getNumbers()
		fmt.Println("Result =", a-b)
	case 3:
		a, b = getNumbers()
		fmt.Println("Result =", a*b)
	case 4:
		a, b = getNumbers()
		if b == 0 {
			fmt.Println("Error: cannot divide by zero")
		} else {
			fmt.Println("Result =", a/b)
		}
	default:
		fmt.Println("Invalid choice")
		return true
	}
	return true
}

func getNumbers() (float64, float64) {
	var a, b float64
	fmt.Print("Enter number A: ")
	fmt.Scanln(&a)
	fmt.Print("Enter number B: ")
	fmt.Scanln(&b)
	return a, b
}
