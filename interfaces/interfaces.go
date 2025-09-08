package main

import (
	"fmt"
	"reflect"
)

/*
	An object of a struct that implements (satisfies) an interface is accepted for usage in all the places where the interface is used.
	This allows flexibility through abstracting out the methods implemented by a struct given that signature the methods signature match the interface implemented.
*/

type message interface {
	Print(string)
}

type letter struct {
	content string
}

func (l letter) Print(from string) {
	fmt.Println("Letter from", from, ":", l.content)
}

func (l letter) ProofRead() {
	fmt.Println("Proof read the letter.")
}

type essay struct {
	content string
}

func (e essay) Print(by string) {
	fmt.Println("Essay by", by, ":", e.content)
}

func PrintContent(obj message, author string) {
	obj.Print(author)
}

func GetContentType(obj message) {
	fmt.Println(obj, reflect.TypeOf(obj))
}

func main() {
	l := letter{content: "This is a letter."}
	PrintContent(l, "Alice")
	e := essay{content: "This is an essay."}
	PrintContent(e, "Bob")

	fmt.Println()
	GetContentType(l)
	GetContentType(e)
}
