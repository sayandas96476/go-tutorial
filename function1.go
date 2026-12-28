package main

import "fmt"

func add(a int, b int) {
	var c = a + b
	fmt.Println("Sum of 2 numbers:", c)
}

func main() {
	add(2, 3)
}

// Sum of 2 numbers: 5
