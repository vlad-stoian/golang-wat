package main

import (
	"fmt"
	"time"
)

func main() {
	t := time.Date(2023, 11, 15, 12, 0, 0, 0, time.UTC)
	// Using generic numbers like 2024-01-02 doesn't work as format string
	fmt.Println("Formatted with 2024-01-02:", t.Format("2024-01-02"))
    // Correct reference date: Mon Jan 2 15:04:05 MST 2006
	fmt.Println("Formatted with 2006-01-02:", t.Format("2006-01-02"))
}
