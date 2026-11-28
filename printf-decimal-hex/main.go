package main

import (
	"fmt"
)

func main() {
	var h int = 42
	fmt.Printf("%d as binary, %d\n", h, h)
	fmt.Printf("%d as hexadecimal, %x\n", h, h)

	a, b, c, d, e, f := 0, 1, 2, 3, 4, 5
	fmt.Printf("%v \t %b \t %#x\n", a, a, a)
	fmt.Printf("%v \t %b \t %x#\n", b, b, b)
	fmt.Printf("%v \t %b \t %x#\n", c, c, c)
	fmt.Printf("%v \t %b \t %x#\n", d, d, d)
	fmt.Printf("%v \t %b \t %x#\n", e, e, e)
	fmt.Printf("%v \t %b \t %x#\n", f, f, f)
}
