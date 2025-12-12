package main

import "fmt"

// doubt
// func sum(name []int) int {
// 	sum := 0
// 	for i := 0; i < len(name); i++ {
// 		sum += name[i]
// 	}
// 	return sum
// }

func main() {

	var name [4]int

	// from user
	// for i := 0; i < 4; i++ {
	// 	fmt.Scan(&name[i])
	// }

	// //inbuilt
	name[0] = 23
	name[1] = 45

	// fmt.Println(name)

	// for i := 0; i < 4; i++ {
	// 	fmt.Print(name[i])
	// }

	array := [4]int{1, 2, 3, 4}
	fmt.Println(array)

	///sum of array
	// res := sum(name)
	// fmt.Println(res)

}
