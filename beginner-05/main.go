package main

import (
	"fmt"
)

func myFunction(a any) {
	res := "myFunction called with argument of type "

	switch v := a.(type) {
	case string:
		res += "string: " + v
	case int:
		res += "int: " + fmt.Sprint(v)
	case float64:
		res += "float64: " + fmt.Sprint(v)
	case bool:
		res += "bool: " + fmt.Sprint(v)
	case nil:
		res += "nil"
	case complex64:
		res += "complex64: " + fmt.Sprint(v)
	case complex128:
		res += "complex128: " + fmt.Sprint(v)
	case uint:
		res += "uint: " + fmt.Sprint(v)
	case uint8:
		res += "uint8: " + fmt.Sprint(v)
	case uint16:
		res += "uint16: " + fmt.Sprint(v)
	case uint32:
		res += "uint32: " + fmt.Sprint(v)
	case uint64:
		res += "uint64: " + fmt.Sprint(v)
	default:
		res += "unknown"
	}
	fmt.Println(res)
}

func demo1() {
	args := []any{"Hello", 42, 3.14, true, nil, complex64(1 + 2i), complex128(3 + 4i), uint(5), uint8(6), uint16(7), uint32(8), uint64(9)}
	for _, arg := range args {
		myFunction(arg)
	}
}

// An interface in Go defines a set of method signatures — a contract.
// Any type that implements all those methods automatically satisfies the interface.
// There is no implements keyword.

// Say we want an Animal interface with a Speak() method:

type Animal interface {
	Speak()
}

// Any type with a Speak() method satisfies Animal — even if it was written
// without knowing this interface exists. This implicit satisfaction is
// one of Go’s most powerful features.

type Dog struct {
	Name string
}

type Cat struct {
	Name string
}

func (d Dog) Speak() {
	fmt.Println(d.Name + " says Woof!")
}

func (c Cat) Speak() {
	fmt.Println(c.Name + " says Meow!")
}

func demo2() {
	// Because both types implement Speak(), we can store them together in a []Animal slice:
	animals := []Animal{
		Dog{Name: "Buddy"},
		Cat{Name: "Whiskers"},
	}
	for _, animal := range animals {
		animal.Speak()
	}
}

type Vehicle interface {
	Drive() string
	Weigh() float64
	IsElectric() bool
	Capacity() int
}

type Car struct {
	weight     float64
	isElectric bool
	capacity   int
}

func (c Car) Drive() string {
	return "Driving the car"
}

func (c Car) Weigh() float64 {
	return c.weight
}

func (c Car) IsElectric() bool {
	return c.isElectric
}

func (c Car) Capacity() int {
	return c.capacity
}

type Bike struct {
	weight     float64
	isElectric bool
	capacity   int
}

func (b Bike) Drive() string {
	return "Riding the bike"
}

func (b Bike) Weigh() float64 {
	return b.weight
}

func (b Bike) IsElectric() bool {
	return b.isElectric
}

func (b Bike) Capacity() int {
	return b.capacity
}

func demo3() {
	// Demonstrate Vehicle interface with Car and Bike
	vehicles := []Vehicle{
		Car{weight: 1500, isElectric: false, capacity: 5},
		Bike{weight: 15, isElectric: true, capacity: 1},
	}
	for _, v := range vehicles {
		fmt.Println(v.Drive())
		fmt.Println("Weight (kg):", v.Weigh())
		fmt.Println("Is Electric:", v.IsElectric())
		fmt.Println("Capacity:", v.Capacity())
		fmt.Println()
	}
}

type Toy interface {
	Play() string
	Color() string
	Shape() string
}

type Ball struct {
	color string
	shape string
}

func (b Ball) Play() string {
	return "Playing with the ball"
}

func demo4() {
	// Demonstrate Toy interface with Ball
	toys := []Toy{
		// The line below throws an error because missing: Color() and Shape()
		// Ball{color: "red", shape: "round"},
	}
	for _, t := range toys {
		fmt.Println(t.Play())
		fmt.Println("Color:", t.Color())
		fmt.Println("Shape:", t.Shape())
		fmt.Println()
	}
}

func main() {
	funcs := []func(){demo1, demo2, demo3, demo4}
	for _, f := range funcs {
		fmt.Println()
		f()
		fmt.Println()
	}
}
