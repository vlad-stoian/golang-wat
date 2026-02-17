package main

import "fmt"

func main() {
	x := 10
	if x > 5 {
		x := 5 // Shadowing outer x
		fmt.Println("Inside if, x =", x)
	}
	fmt.Println("Outside if, x =", x)
}
