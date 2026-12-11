package main

import (
	"fmt"
)

func demo1() {
	var days = [...]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	var months = [...]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}

	fmt.Println(days)
	fmt.Println(months)

	fmt.Println("Number of days in a week:", len(days))
	fmt.Println("Number of months in a year:", len(months))

	fmt.Println("If today is", days[5], "then 16 days from now is", days[(5+16)%len(days)])
	fmt.Println("If today is", months[8], "then 21 months from now is", months[(8+21)%len(months)])
	fmt.Println("Demo1 function executed")
	fmt.Println("Weekdays:", days[1:6])
}

func demo2() {
	var employeeDetail = map[string]string{
		"name":    "John Doe",
		"age":     "30",
		"address": "123 Main St",
	}
	fmt.Println("Employee Details:", employeeDetail)
	fmt.Println("Let me introduce you to", employeeDetail["name"], "who is", employeeDetail["age"], "years old and lives at", employeeDetail["address"])
}

func demo3() {
	type Company struct {
		name          string
		address       string
		employeeCount int
		industry      string
	}
	var myCompany = Company{
		name:          "Tech Corp",
		address:       "456 Tech Ave",
		employeeCount: 100,
		industry:      "Technology",
	}
	fmt.Println("He works at", myCompany.name, "located at", myCompany.address)

	var johnsCompany Company
	johnsCompany = myCompany
	fmt.Println("Company Details:", johnsCompany)

	johnsCompany.employeeCount += 25
	fmt.Println("Updated company Details:", johnsCompany)
}

func demo4() {
	type Task struct {
		title  string
		length int
	}
	type Work struct {
		date  string
		tasks []Task
	}

	todayWork := Work{
		date: "2024-06-10",
		tasks: []Task{
			{title: "Task 1", length: 2},
			{title: "Task 2", length: 3},
		},
	}
	fmt.Println("For the date", todayWork.date, ", John has ", len(todayWork.tasks), "tasks to complete.")
	for i, task := range todayWork.tasks {
		fmt.Printf("Task %d: %s, Length: %d hours\n", i+1, task.title, task.length)
	}
}

func main() {
	fmt.Println("Hello World")
	demo1()
	demo2()
	demo3()
}
