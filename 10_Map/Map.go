package main

import "fmt"

func main() {
	// map_name := make(map[data_type_for_key]data_type_for_value)
	ma_p := make(map[int]int)
	ma_p[0] = 1
	ma_p[1] = 2
	fmt.Println(ma_p)
	// to get value at particular key
	fmt.Println(ma_p[1])
	delete(ma_p, 1)
	fmt.Println(ma_p)
}
