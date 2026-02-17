package main

import "fmt"

func main() {
	// Leading zero means octal
	a := 10
	b := 010
    c := 0o10

	fmt.Printf("10 = %d\n", a)
	fmt.Printf("010 = %d\n", b)
    fmt.Printf("0o10 = %d\n", c)
}
