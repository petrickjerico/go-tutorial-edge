package main

import (
	"fmt"
)

// Do Addition
func Add(x int, y int) int {
	return x + y
}

func main() {
	fmt.Println("Hello, World!")
	fmt.Println("2 + 3 =", Add(2, 3))
}
