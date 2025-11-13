package main

import (
	"fmt"
	"sort"
)

// Employee struct
type Employee struct {
	EmployeeID       int
	FullName         string
	PerformanceScore int
}

// Function to get rating
func getRating(score int) string {
	if score < 50 {
		return "Needs Improvement"
	}
	if score < 75 {
		return "Meets Expectations"
	}
	if score < 90 {
		return "Exceeds Expectations"
	}
	return "Outstanding"
}

func main() {

	// Contoh data manual (tanpa SQL)
	employees := []Employee{
		{EmployeeID: 3, FullName: "Cindy Brown", PerformanceScore: 40},
		{EmployeeID: 1, FullName: "Alice Johnson", PerformanceScore: 92},
		{EmployeeID: 2, FullName: "Bob Martin", PerformanceScore: 71},
	}

	// Sort by EmployeeID ascending
	sort.Slice(employees, func(i, j int) bool {
		return employees[i].EmployeeID < employees[j].EmployeeID
	})

	// Print output sesuai format
	for _, emp := range employees {
		rating := getRating(emp.PerformanceScore)

		fmt.Printf("%s (ID: %d) has a performance rating of: %s\n",
			emp.FullName, emp.EmployeeID, rating)
	}
}
