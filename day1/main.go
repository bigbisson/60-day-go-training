package main

import "fmt"

func main() {
	Welcome()
	PrintVariables()
	PrintConstants()

	var continueCalc string
	for {
		Calculator()
		println("Do you want to use the calculator again? (y/n):")
		_, err := fmt.Scanln(&continueCalc)
		if err != nil {
			// clear bad input
			continue
		}
		if continueCalc != "y" && continueCalc != "Y" {
			break
		}
	}
}
