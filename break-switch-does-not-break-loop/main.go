package main

import "fmt"

func main() {
loop:
	for i := 0; i < 3; i++ {
		fmt.Printf("Loop %d\n", i)
		switch i {
		case 1:
			fmt.Println("Breaking switch (but not loop!)")
			break
        case 2:
            fmt.Println("Breaking loop explicitly")
            break loop
		}
	}
    fmt.Println("Done")
}
