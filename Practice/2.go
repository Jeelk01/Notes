package main

import "fmt"

func main() {
	var num int = 23

	if num % 2 == 0 {
		fmt.Printf("The number %d is Even.", num)
	} else {
		fmt.Printf("The number %d is Odd.", num)
	}
}
