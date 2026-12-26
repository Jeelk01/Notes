package main

import "fmt"

func main(){
	var num int = 5
	var sum int = 0

	i := num
	for i > 0{
		sum = sum + i
		i--
	}

	fmt.Printf("The sum of %d natural number is %d.", num, sum)
}