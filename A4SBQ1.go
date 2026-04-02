package main

import "fmt"

type Student struct {
	Name  string
	Roll  int
	Grade string
}

func (s *Student) Show() {
	fmt.Println("Name:", s.Name)
	fmt.Println("Roll:", s.Roll)
	fmt.Println("Grade:", s.Grade)
}

func main() {
	stu := &Student{Name: "Alice", Roll: 101, Grade: "A"}
	stu.Show()
}