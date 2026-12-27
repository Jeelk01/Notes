package main

import "fmt"

func main() {
	var num int = 599
	var digits int = 0

	for num > 0{
		num/=10
		digits++
	}

	fmt.Printf("The digit count in provided number is %d.", digits)
}
