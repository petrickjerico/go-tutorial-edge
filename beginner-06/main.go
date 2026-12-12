package main

import (
	"fmt"
)

var name string
var counter int

var WhatIsThe = AnswerToLife()

func AnswerToLife() int {
	return 42
}

func init() {
	fmt.Println("First init function...")
	name = "Go Tutorial"
	WhatIsThe = 0
	counter += 1
}

func init() {
	fmt.Println("Second init function...")
	counter += 1
}

func main() {
	fmt.Println("Main function...")
	fmt.Println("Program name:", name)
	if WhatIsThe == 0 {
		fmt.Println("It's all a lie.")
	}
	fmt.Println("Counter value:", counter)
}
