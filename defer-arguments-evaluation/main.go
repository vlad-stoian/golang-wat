package main

import "fmt"

func main() {
	i := 0
	defer fmt.Println("Deferred value of i:", i)
	i++
	fmt.Println("Current value of i:", i)
}
