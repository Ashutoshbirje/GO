package main

import "fmt"

/// pointer
func swap(a *int, b *int) {
	var temp int
	temp = *a
	*a = *b
	*b = temp
}
func main() {
	x, y := 10, 20
	fmt.Println(x, y)
	swap(&x, &y)
	fmt.Println(x, y)
}
