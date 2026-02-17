package main

import "fmt"

func main() {
	var x *int = nil
	var i interface{} = x

	if i != nil {
		fmt.Println("i is not nil, even though x is nil!")
		fmt.Printf("Value of i: %v, Type of i: %T\n", i, i)
	}
}
