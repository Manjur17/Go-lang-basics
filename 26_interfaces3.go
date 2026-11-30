package main
import "fmt"

type any interface{} // any is an alias for the empty interface, which can hold values of any type

func main() {
	var i any
	var j interface{} // j is an empty interface, which can hold values of any type
	//both i and j can hold values of any type, 
	// but i is of type any (alias for interface{}) and j is of type interface{}
	describe(i)
	describe(j)

	i = 42
	describe(i)

	i = "hello"
	describe(i)
}

func describe (i interface{}) {
	fmt.Printf(" (%v, %T)\n", i, i)
}