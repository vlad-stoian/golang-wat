package main

import "fmt"

func main() {
	var m map[string]string

	// Reading from nil map is safe
	val := m["key"]
	fmt.Printf("Read from nil map: %q\n", val)

	// Writing to nil map panics
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered from panic:", r)
		}
	}()
	fmt.Println("Attempting to write to nil map...")
	m["key"] = "value"
}
