package main
import "fmt"

var a int = 1
b := 2
const pi = 3.14
var s string = "hello"

func main() {
	fmt.Println(a)
	fmt.Println(b)
	fmt.Println(pi)
	fmt.Println(s)
}


/*error: b := 2 outside of function */