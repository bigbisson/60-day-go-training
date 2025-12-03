package main

import "fmt"

func main() {
	Welcome()
	PrintVariables()
	PrintConstants()

	println("You want to use the calculator? (y/n):")
	var continueCalc string
	fmt.Scanln(&continueCalc)
	if continueCalc == "y" || continueCalc == "Y" {
		for {
			if !Calculator() {
				break
			}
		}
	}
}
