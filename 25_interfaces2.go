package main
import "fmt"

type I interface {
	M ()
}

type T struct {
	S string 
}

// This method means type T implements the interface I,
// but we don't need to explicitly declare that it does so.
func (t T) M() {
	fmt.Println(t.S)
}

func main() {
	var i I = T{"hello"} // i is of type I, and holds a value of type T assigning a value of type T to an interface variable of type I
	i.M()

	// if we have a nil interface value, we can't call methods on it.
	var i2 I
	describe(i2)
	// i2.M() // This will cause a runtime panic: calling method on nil interface value 
	// as i2 is nil and does not hold any concrete value that implements the interface I

	err := broken()
	fmt.Println(err == nil) // FALSE! Because the interface's dynamic type is *MyError
}


type MyError struct{}
func (e *MyError) Error() string { 
	return "failed" 
}

func broken() error {
	var err *MyError = nil
	return err // Wraps (*MyError, nil) inside the error interface!
}
