package main

import "fmt"

func main() {

	// var a int
	// fmt.Scanln(&a)
	// switch a {
	// case 1:
	// 	fmt.Println("one")
	// case 2:
	// 	fmt.Println("two")
	// default:
	// 	fmt.Println("no")
	// }

	var a float32
	fmt.Scanln(&a)
	switch a {
	case 2.3:
		fmt.Println("one")
	case 4.5:
		fmt.Println("two")
	default:
		fmt.Println("no")
	}

}
