package main

import "fmt"

func main() {
	var a int = 1
	var b int = 2
	var c int = 3

	var largest int

	if a > b {
		if a > c {
			largest = a
		} else {
			largest = c
		}
	} else {
		if b > c {
			largest = b
		} else {
			largest = c
		}
	}

	fmt.Println("The largest number", largest)
}
