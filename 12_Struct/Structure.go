package main

import (
	"fmt"
	"os"
    "io"
)

type player struct {
	f_name  string
	l_name  string
	age     int
	country string
}

func main() {
	var player1 = player{"virat", "ashutosh", 34, "India"}
	fmt.Println(player1)
	name := player1.f_name
	fmt.Println(name)

	// method 2
	player2 := player{f_name: "Aadarsh", l_name: "shau", country: "Pakistan", age: 45}
	fmt.Println(player2)

	
	file,err := os.Create("first.txt");
	if err!=nil {
        panic(err);
	}

	io.WriteFile(file,"helle world");

	file.Close();

}
