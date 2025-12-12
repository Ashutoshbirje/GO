package main

import "fmt"

func main() {
	// name := make([]int, 4)

	slice1 := make([]int, 6, 100)
	//inbuilt
	slice1[0] = 2
	slice1 = append(slice1, 3, 4, 6, 3)
	fmt.Println(slice1)

	slice2 := []int{1, 2, 3}
	fmt.Println(slice2)

	fmt.Println(cap(slice1))
	fmt.Println(len(slice1))
}
