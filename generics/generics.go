package main

import "fmt"

type element[T any] struct {
	next *element[T]
	val  T
}

type List[T any] struct {
	head, tail *element[T]
}

func (l *List[T]) Push(v T) {
	if l.tail == nil {
		l.head = &element[T]{
			val: v,
		}
		l.tail = l.head
	} else {
		l.tail.next = &element[T]{val: v}
		l.tail = l.tail.next
	}
}

func (l *List[T]) Display() {
	fmt.Println("List:")
	for i := l.head; i != nil; i = i.next {
		fmt.Print((*i).val)
		if i.next != nil {
			fmt.Print(",")
		}
	}
	fmt.Println()
}

func Clone[S ~[]T, T any](s S) S {
	var result S
	result = append(result, s...)
	return result
}

func main() {
	l := List[int]{}
	l.Push(1)
	l.Push(2)
	l.Push(3)
	l.Display()

	fmt.Println("Clone example")
	data := []string{"Hello", "World"}
	copy := Clone(data)
	fmt.Println(copy)
}
