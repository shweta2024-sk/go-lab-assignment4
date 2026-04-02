package main

import (
	"fmt"
	"sort"
)

type Student struct {
	RollNo     int
	Name       string
	Percentage float64
}

type StudentOps struct {
	Students []Student
}

func (s StudentOps) ShowDescending() {
	sort.Slice(s.Students, func(i, j int) bool {
		return s.Students[i].Percentage > s.Students[j].Percentage
	})
	for _, stu := range s.Students {
		fmt.Printf("RollNo: %d, Name: %s, Percentage: %.2f\n", stu.RollNo, stu.Name, stu.Percentage)
	}
}

func main() {
	var n int
	fmt.Print("Enter number of students: ")
	fmt.Scan(&n)

	students := make([]Student, n)
	for i := 0; i < n; i++ {
		fmt.Printf("Enter RollNo, Name, Percentage for student %d: ", i+1)
		fmt.Scan(&students[i].RollNo, &students[i].Name, &students[i].Percentage)
	}

	ops := StudentOps{Students: students}
	fmt.Println("\nStudents in descending order of percentage:")
	ops.ShowDescending()
}