package main
import "fmt"

func add1(a int, b int) int {
	res := a + b
	return res
}

func add(a, b int) (x, y int) {
	res := a + b
	diff := a - b
	// mult := a * b
	// div := a / b
	return res, diff
}
func check(a int) string {
	if a%2 == 0 {
		return "EVEN"
	} else {
		return "ODD"
	}
}

func main() {
	a, b := 1, 2
	result, result2 := add(a, b)
	fmt.Println(result, result2)
	s := check(a)
	fmt.Println(s)
}
