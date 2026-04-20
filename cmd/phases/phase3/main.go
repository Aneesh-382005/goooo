package main

import (
	"errors"
	"fmt"
)

func main() {
	var printValue string = "Hello, World"
	printMe(printValue)

	var numerator int = 10
	var denominator int = 0
	result, remainder, err := intDivision(numerator, denominator)
	if err != nil {
		fmt.Println(err.Error())
	} else if remainder == 0 {
		fmt.Printf("The result of the integer division is %v with no remainder", result)
	} else {
		fmt.Printf("The result of the integer division is %v with a remainder of %v", result, remainder)
	}

}

func printMe(printValue string) {
	fmt.Println(printValue)
}

func intDivision(numerator int, denominator int) (float32, int, error) {
	var err error
	if denominator == 0 {
		err = errors.New("Cannot Divide by Zero")
		return 0, 0, err
	}

	var result float32 = float32(numerator) / float32(denominator)
	var remainder int = numerator % denominator
	return result, remainder, err
}
