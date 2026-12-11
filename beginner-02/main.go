package main

import (
	"fmt"
)

func demo1() {
	// DEMO 1: Integer Overflow
	// If you were to overflow an integer at runtime,
	// then you may start seeing odd results.
	fmt.Println("1. Starting integer overflow demonstration")
	var myint int8
	for i := 0; i < 129; i++ {
		myint += 1
	}
	fmt.Println(myint) // prints out -127
	// The above loop demonstrates integer overflow for int8 type.
}

func demo2() {
	// DEMO 2: Cross-type Operation
	// Demonstrates how to handle operations between different numeric types.
	fmt.Println("2. Starting cross-type operation demonstration")
	var men uint8
	men = 5
	var women int16
	women = 6

	var people int
	// the next line will cause a compile-time error if uncommented
	// people = men + women

	// this handles converting to a standard format
	// and is legal within your go programs
	people = int(men) + int(women)
	fmt.Println(people) // prints out 11
}

func demo3() {
	// DEMO 3: Floating Point Precision
	// Demonstrates the limitations of floating point numbers.
	fmt.Println("3. Starting floating point precision demonstration")
	var maxFloat32 float32
	maxFloat32 = 16777216

	// Expected: true, because adding 10 to maxFloat32 does not change its value due to precision limitations
	fmt.Println("maxFloat32:", maxFloat32)
	fmt.Println(maxFloat32 == maxFloat32+10)

	// printing the actual values to see the precision issues
	fmt.Println(maxFloat32 + 10)

	// adding a large number to see if precision is maintained
	fmt.Println(maxFloat32 + 2000000)

	// converting from int to float
	var myint2 int
	myfloat := float64(myint2)
	fmt.Println(myfloat)

	// converting from float to int
	var myfloat2 float64
	myint3 := int(myfloat2)
	fmt.Println(myint3)
}

func demo4() {
	// DEMO 4: Boolean Operations
	// Demonstrates basic boolean operations.
	fmt.Println("4. Starting boolean demonstration")
	var amazing bool
	amazing = true
	if amazing {
		fmt.Println("Amazing is true")
	} else {
		fmt.Println("Amazing is false")
	}

	// DEMO 4.1: Boolean AND and OR operations
	var isTrue bool = true
	var isFalse bool = false
	// AND
	if isTrue && isFalse {
		fmt.Println("Both Conditions need to be True")
	}
	// OR - not exclusive
	if isTrue || isFalse {
		fmt.Println("Only one condition needs to be True")
	}
}

func demo5() {
	// DEMO 5: String Operations
	// Demonstrates basic string operations.
	fmt.Println("5. Starting string operations demonstration")
	var str1 string = "Hello"
	var str2 string = "World"
	fmt.Println(str1 + " " + str2) // prints "Hello World"
}

func demo6() {
	// DEMO 6: Constants
	// Demonstrates the use of constants in Go.
	fmt.Println("6. Starting constants demonstration")
	const pi = 3.14
	const greeting = "Hello, Go!"
	fmt.Println("Value of pi:", pi)
	fmt.Println("Greeting:", greeting)
}

func main() {
	fmt.Println("Hello World")

	demo1()
	demo2()
	demo3()
	demo4()
	demo5()
	demo6()
}
