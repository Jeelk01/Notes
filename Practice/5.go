package main

import "fmt"

func main(){
	var num int = 5
	var fectorial int = 1
	for i:=1 ; i <= num ; i++{
		fectorial = fectorial * i
	}

	fmt.Printf("The fectorial for %d is %d.", num, fectorial)
}