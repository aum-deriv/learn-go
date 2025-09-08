package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	var message = "مرحبًا"

	fmt.Println("Length of bytes comprising all the runes for", message, ":\n", len(message), "bytes")

	fmt.Println("------\nHex value of the runes:")
	for i := range len(message) {
		fmt.Printf("%x ", message[i])
	}

	fmt.Println("\n------\nCount of runes:\n", utf8.RuneCountInString(message))

	fmt.Println("\n------\nRunes:")
	for iteratorRune, rune := range message {
		fmt.Printf("%#U starts at %d\n", rune, iteratorRune)
	}
}
