package main

import (
	"fmt"
	"strings"
)

func main() {
	// TrimRight removes characters in the cutset, not the suffix string
	s := strings.TrimRight("banana", "na")
	fmt.Printf("strings.TrimRight(\"banana\", \"na\") = %q\n", s)
    // Expected "bana" if suffix, but actually "b"
}
