package main

import "fmt"

var a int = 1

//b := 2
const pi = 3.14

var s string = "hello"

func main() {
	fmt.Println(a)
	fmt.Println(pi)
	fmt.Println(s)
}

/*
:= only works inside a function.
Outside functions, every statement must start with a keyword such as var, const, func or type, and b := 2 doesn't.
*/
