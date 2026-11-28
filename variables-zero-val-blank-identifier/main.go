package main

import (
	"fmt"
)

func main() {
	a := 43
	fmt.Println(a)
	b, c, d, _, f := 0, 1, 2, 3, "happy"
	fmt.Println(b, c, d, f)
	// this would not work
	/*
		b, c, d, e := 0, 1, 2, 3
		fmt.Println(b, c, d)

		// ERR: declared and not used: e
	*/
	// this does work
	/*
		var g int
		fmt.Printf("%d\n", g)
		g = 12
		fmt.Printf("%d\n", g)
		// DECLARE a variable to hold a VALUE of certain TYPE
		// then ASSIGN a VALUE of that TYPE to the variable
		// initializing a variable
		var h int = 44
		fmt.Printf("%d\n", h)
	*/

}
