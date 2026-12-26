package main

import (
	"fmt"
)

func main() {
	var num int = 153
	var workingCopy int = num
	var cubeSum int = 0

	if workingCopy < 0 {
		fmt.Printf("The number %d is not armstrong number.", num)
	}

	for workingCopy > 0 {
		var digit int = workingCopy % 10

		cubeSum += digit * digit * digit

		workingCopy /= 10
	}

	if num == cubeSum {
		fmt.Printf("The number %d is armstrong number.", num)
	} else {
		fmt.Printf("The number %d is not armstrong number.", num)
	}

}
