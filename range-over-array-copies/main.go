package main

import "fmt"

func main() {
	arr := [3]int{1, 2, 3}

	fmt.Println("Original array:", arr)

	for i, v := range arr {
		if i == 0 {
			arr[1] = 100 // Modify the original array
			arr[2] = 200
		}
        // v is a copy from the array at the start of the range loop
		fmt.Printf("Index %d: v=%d (current arr[%d]=%d)\n", i, v, i, arr[i])
	}

    fmt.Println("Final array:", arr)
}
