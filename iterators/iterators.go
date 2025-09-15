package main

import (
	"fmt"
	"iter"
)

type element[T any] struct {
	next  *element[T]
	value T
}

type List[T any] struct {
	head, tail *element[T]
}

func (lst *List[T]) Push(v T) {
	if lst.tail == nil {
		lst.head = &element[T]{value: v}
		lst.tail = lst.head
	} else {
		lst.tail.next = &element[T]{value: v}
		lst.tail = lst.tail.next
	}
}

func (lst *List[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for e := lst.head; e != nil; e = e.next {
			if !yield(e.value) {
				return
			}
		}
	}
}

func main() {

	lst := List[int]{}
	lst.Push(1)
	lst.Push(2)
	lst.Push(3)

	for e := range lst.All() {
		fmt.Println(e)
	}
}
