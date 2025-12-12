package main

import "fmt"

func main() {
	var a int = 5
	if a <= 5 {
		fmt.Println("YES")
	}

	if a <= 4 {
		fmt.Println("NO")
	} else {
		fmt.Println("YES")
	}

	if a <= 4 {
		fmt.Println("NO")
	} else if a <= 7 {
		fmt.Println("YES")
	} else {
		fmt.Println("HI")
	}

}
