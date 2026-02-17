package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	jsonData := []byte(`{"id": 1234567890123456789}`)
	var result map[string]interface{}

	if err := json.Unmarshal(jsonData, &result); err != nil {
		panic(err)
	}

	// Numbers are unmarshaled as float64 by default
	fmt.Printf("Original: 1234567890123456789\n")
	fmt.Printf("Unmarshaled: %v (Type: %T)\n", result["id"], result["id"])
    fmt.Printf("Float representation: %f\n", result["id"])
}
