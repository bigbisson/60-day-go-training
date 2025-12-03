package main

import "fmt"

func Welcome() {
	fmt.Println("Welcome to Day 1 of Golang Training!")
}

func PrintVariables() {
	var a int = 10
	var b = 20

	fmt.Println(a + b)

	var (
		name  = "John"
		age   = 20
		email = "john@example.com"
	)

	fmt.Println(name, age, email)
}

func PrintConstants() {
	const PI = 3.14
	fmt.Println(PI)
}
