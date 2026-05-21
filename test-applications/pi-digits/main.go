package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: pi-digits <digits-after-decimal>")
		os.Exit(2)
	}

	digits, err := strconv.Atoi(os.Args[1])
	if err != nil || digits < 0 {
		fmt.Fprintf(os.Stderr, "invalid digit count %q: expected a non-negative integer\n", os.Args[1])
		os.Exit(2)
	}

	result := CalculatePi(digits)
	fmt.Println(result)
}
