package main

import "fmt"

func main() {
	countUp()
}

// countUp prints the whole numbers from a first number up to a last
// number, one per line.
func countUp() {
	for number := 1; number <= 30; number++ {
		fmt.Println(number)
	}
}
