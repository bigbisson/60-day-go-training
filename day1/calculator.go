package main

import (
	"fmt"
)

func Calculator() {
	var choice int
	fmt.Println("=== Go Calculator ===")
	fmt.Println("1) Add")
	fmt.Println("2) Subtract")
	fmt.Println("3) Multiply")
	fmt.Println("4) Divide")
	fmt.Print("Choose: ")
	fmt.Scanln(&choice)

	var a, b float64
	fmt.Print("Enter number A: ")
	fmt.Scanln(&a)
	fmt.Print("Enter number B: ")
	fmt.Scanln(&b)

	switch choice {
	case 1:
		fmt.Println("Result =", a+b)
	case 2:
		fmt.Println("Result =", a-b)
	case 3:
		fmt.Println("Result =", a*b)
	case 4:
		if b == 0 {
			fmt.Println("Error: cannot divide by zero")
		} else {
			fmt.Println("Result =", a/b)
		}
	default:
		fmt.Println("Invalid choice")
	}
}
