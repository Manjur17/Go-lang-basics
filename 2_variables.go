package main

var a,b int = 10, 5 // declaring multiple variables of the same type in a single line outside functions

// declaring multiple variables of different types in a single line outside functions
var (
	serverHost = "localhost"
	serverPort = 8080
	isDebug    bool // defaults to false
)

const pi = 3.141592653589793238462643383279 // Untyped float constant
var f32 float32 = pi                        // Fits cleanly without casting
var f64 float64 = pi                        // Also fits cleanly

// Demonstrating unused parameters in a function
// Compiles cleanly even though 'unusedParam' is never read
func handler(usedParam int, unusedParam string) int {
	return usedParam * 2
}

func main() {
	// `var` declares 1 or more variables.
	var a = "initial"
	fmt.Println(a)

	// You can declare multiple variables at once.
	var b, c int = 1, 2
	fmt.Println(b, c)

	// Go will infer the type of initialized variables.
	var d = true
	fmt.Println(d)

	// Variables declared without a corresponding
	// initialization are _zero-valued_. For example, the
	// zero value for an `int` is `0`.
	var e int
	fmt.Println(e)

	// The `:=` syntax is shorthand for declaring and
	// initializing a variable, e.g. for
	// `var f string = "apple"` in this case.
	// This syntax is only available inside functions.
	f := "apple"
	fmt.Println(f)

	var c1 int = 20 // declaring a variable of type int and assigning a value to it
	var d1 = 30     // declaring a variable without specifying the type, Go will infer the type based on the assigned value
	e1 := 40        // shorthand for declaring and initializing a variable, Go will infer the type
	var f1 int    // declaring a variable without assigning a value, it will have the zero value for its type (0 for int)
	var g bool = true // declaring a boolean variable and assigning a value to it
	h := serverHost // shorthand for declaring and initializing a variable with a string value
	
	// Demonstrating variable shadowing
	x := 10
	if true {
		x := 20 // Shadows outer x! Does NOT modify outer x.
		fmt.Println("Inner:", x) // 20
	}
	println("Outer:", x) // Still 10!

	// Temporary Debug Workaround 
	_ = handler(5, "unused") // Call the function to avoid unused parameter error

	v := "Hello, World!" // declaring a variable of type string and assigning a value to it
	v = "Hello, Go!"
	// v = 9 // This will cause a compile-time error because v was previously declared as a string and cannot be reassigned to an int.
	
	println("Value of a:", a)
	println("Value of b:", b)
	println("Value of c:", c)
	println("Value of d:", d)
	println("Value of e:", e)
	println("Value of f:", f)
	println("Value of g:", g)
	println("Value of h:", h)
	println("Value of f:", f)
	println("Value of g:", g)
	println("Value of h:", h)
	println("Value of serverHost:", serverHost)
	println("Value of serverPort:", serverPort)
	println("Value of isDebug:", isDebug)

	// Demonstrating type conversion
	var a1 int = 10
	var b1 int64 = 20
	// sum := a1 + b1        // Compile error: mismatched types int and int64
	sum := int64(a1) + b1    // Valid explicit conversion
}