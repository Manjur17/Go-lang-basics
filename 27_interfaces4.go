package main
import "fmt"

func do(i interface{}) {
	// A _type switch_ is like a regular switch statement, but the cases in a type switch specify types, not values.
	// You can use a type switch to discover the dynamic type of an interface value.
	//Until we know the dynamic type of the interface value, we cannot call methods on it or access its underlying value or do any operations on it.
	//v : i + 2 // This will cause a compile-time error: invalid operation: i + 2 (mismatched types interface{} and int)
	switch v := i.(type) {
	case int:
		fmt.Printf("It's an int: %d\n", v)
	case string:
		fmt.Printf("It's a string: %q\n", v)
	default:
		fmt.Printf("I don't know about type %T! \n", v)
	}
}

func main() {
	var i interface{} = "hello"
	s := i.(string) // type assertion: i holds a value of type string, so we can assert that and assign it to s
	fmt.Println(s) // prints "hello"

	S, ok := i.(string) // type assertion with a check: ok will be true if i holds a string, false otherwise
	fmt.Println(s, ok)

	f, ok := i.(float64) // type assertion with a check: ok will be true if i holds a float64, false otherwise
	fmt.Println(f, ok) // prints "0 false" because i does not hold a float64

	f = i.(float64) // This will panic at runtime because i does not hold a float64 value.
	fmt.Println(f)

	do(21)
	do("hello")
	do(true)
}