package main

import (
	"os"
	
	"fmt"
)

func main() {
	const (
		// _         = iota
		KB uint64 = 1 << (10 * iota)
		MB
	)
	fmt.Println(MB)
}
