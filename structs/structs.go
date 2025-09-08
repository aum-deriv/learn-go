package main

import "fmt"

type person struct {
	name string
	age  int
}

func newPerson(name string, age int) *person {
	return &person{
		name: name,
		age:  age,
	}
}

func main() {
	s0 := person{name: "Aum", age: 24}
	fmt.Println("This is a new struct:", s0)
	s0.age = 25
	fmt.Println("After modifying age:", s0)

	s1 := newPerson("Bob", 20)
	fmt.Println("newPerson returns pointer to a newly created struct object:", s1)
	s1.age = 21 // automatic deref using dot notation, alternate: (*s1).age
	fmt.Println("After modifying age:", s1)

	s2 := struct {
		model string
		year  int
	}{
		"Mazda3",
		2025,
	}
	fmt.Println("Anonymous struct:", s2)
}
