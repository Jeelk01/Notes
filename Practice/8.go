package main

import "fmt"

func main() {
	var num int = 599
	var reversed int = 0

	var isNegative bool = num < 0

	if isNegative  {
		num*=-1
	}

	for num > 0{
		var digit int = num % 10
		num /= 10
		reversed = reversed*10 + digit
	}

	if isNegative{
		reversed*= -1
	}

	fmt.Printf("The reversed number is %d.", reversed)
}
