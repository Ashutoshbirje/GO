package main

import "fmt"

func main() {
	for i := 0; i < 11; i++ {
		fmt.Print(i)
		fmt.Print(" ")
		// fmt.Print(i," ")
		// fmt.Print("%d",i)
	}
	fmt.Println()

	var j int = 0
	for j != 4 {
		fmt.Print(j, " ")
		j++
	}
}
