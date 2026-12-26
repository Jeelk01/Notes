package main

import "fmt"

func main() {
	var num int = 5
	for i := 1; i <= 10; i++ {
		fmt.Printf("%d x %d = %d\n", num, i, num*i)
	}
}
