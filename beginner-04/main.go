package main

import (
	"fmt"
)

func greet(firstname string, lastname string) string {
	greeting := "Hello, " + firstname + " " + lastname
	return greeting
}

func demo1() {
	fmt.Println(greet("Alice", "Smith"))
}

func greetWithWError(firstname string, lastname string) struct {
	greeting string
	err      error
} {
	if firstname == "" || lastname == "" {
		return struct {
			greeting string
			err      error
		}{"", fmt.Errorf("firstname and lastname cannot be empty")}
	}
	greeting := "Hello, " + firstname + " " + lastname
	return struct {
		greeting string
		err      error
	}{greeting, nil}
}

func demo2() {
	funcs := []struct {
		greeting string
		err      error
	}{
		greetWithWError("Bob", ""),
		greetWithWError("Charlie", "Brown"),
	}
	for _, f := range funcs {
		if f.err != nil {
			fmt.Println("Error:", f.err)
		} else {
			fmt.Println(f.greeting)
		}
	}
}

func addName(addType string) func(name string) string {
	completeName := "Brennan"

	switch addType {
	case "first":
		return func(name string) string {
			completeName = name + " " + completeName
			return completeName
		}
	case "last":
		return func(name string) string {
			completeName = completeName + " " + name
			return completeName
		}
	default:
		return func(name string) string {
			return ""
		}
	}
}

func demo3() {
	addFirstName := addName("first")
	addLastName := addName("last")
	fmt.Println("First Name:", addFirstName("Paul"))
	fmt.Println("Last Name:", addLastName("Lee"))
}

func main() {
	funcs := []func(){demo1, demo2, demo3}
	for _, f := range funcs {
		fmt.Println()
		f()
		fmt.Println()
	}
}
