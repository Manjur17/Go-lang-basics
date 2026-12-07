// _Slices_ are an important data type in Go, giving
// a more powerful interface to sequences than arrays.

package main

import (
	"fmt"
	"slices"
)

func main() {

	names := [4]string{
		"John",
		"Paul",
		"George",
		"Ringo",
	}
	fmt.Println(names) //normal array

	// A slice is formed by specifying two indices, a low and
	// high bound, separated by a colon:
	//All slices are references to the same array in memory.
	a := names[0:2]
	b := names[1:3]
	fmt.Println(a, b)
	b[0] = "XXX" // slices are references to arrays, so modifying the slice modifies the corresponding elements of its underlying array.
	fmt.Println(a, b)
	fmt.Println(names)

	// Unlike arrays, slices are typed only by the
	// elements they contain (not the number of elements).
	// An uninitialized slice equals to nil and has length 0.
	var s []string
	fmt.Println("uninit:", s, s == nil, len(s) == 0)

	q := [6]int{2, 3, 5, 7, 11, 13}
	fmt.Println(q)
	r := [6]bool{true, false, true, true, false, true}
	fmt.Println(r)
	s1 := []struct {
		i int
		b bool
	}{{12, true}, {13, false}, {5, true}, {7, true}, {11, false}, {13, true}}
	fmt.Println(s1)

	//capacity of a slice is the number of elements in the underlying array,
	//even on modifying the slice itself. The length of a slice is the number of elements it contains.
	//But the capacity of a slice is the number of elements in the underlying array and not the length,
	// even on modifying the slice itself.
	intSlice := []int{2, 3, 5, 7, 11, 13}
	intSlice = intSlice[1:4]                            // slices can be re-sliced, and can extend up to the capacity of the underlying array.
	fmt.Println(intSlice, len(intSlice), cap(intSlice)) // [3 5 7] 3 5
	intSlice = intSlice[:2]
	fmt.Println(intSlice, len(intSlice), cap(intSlice)) // [3 5] 2 5
	intSlice = intSlice[1:]
	fmt.Println(intSlice, len(intSlice), cap(intSlice)) // [5] 1 4

	var nilSlice []int
	fmt.Println(nilSlice, len(nilSlice), cap(nilSlice)) // [] 0 0
	// nil slices
	if nilSlice == nil {
		fmt.Println("nil!")
	}

	// To create a slice with non-zero length, use
	// the builtin `make`. Here we make a slice of
	// `string`s of length `3` (initially zero-valued).
	// By default a new slice's capacity is equal to its
	// length; if we know the slice is going to grow ahead
	// of time, it's possible to pass a capacity explicitly
	// as an additional parameter to `make`.
	intA := make([]int, 5) // make([]T, length, capacity)
	printSlice("a", intA)  // len=5 cap=5 [0 0 0 0 0]
	intB := make([]int, 0, 5)
	printSlice("b", intB) // len=0 cap=5 []
	intC := intB[:2]
	printSlice("c", intC)
	intD := intC[2:5]
	printSlice("d", intD) // len=3 cap=3 [0 0 0]
	s = make([]string, 3)
	fmt.Println("emp:", s, "len:", len(s), "cap:", cap(s))

	// We can set and get just like with arrays.
	s[0] = "a"
	s[1] = "b"
	s[2] = "c"
	fmt.Println("set:", s)
	fmt.Println("get:", s[2])

	// `len` returns the length of the slice as expected.
	fmt.Println("len:", len(s))

	// In addition to these basic operations, slices
	// support several more that make them richer than
	// arrays. One is the builtin `append`, which
	// returns a slice containing one or more new values.
	// Note that we need to accept a return value from
	// `append` as we may get a new slice value.
	s = append(s, "d")
	s = append(s, "e", "f")
	fmt.Println("apd:", s)

	// Slices can also be `copy`'d. Here we create an
	// empty slice `c` of the same length as `s` and copy
	// into `c` from `s`.
	c := make([]string, len(s))
	copy(c, s)
	fmt.Println("cpy:", c)

	// Slices support a "slice" operator with the syntax
	// `slice[low:high]`. For example, this gets a slice
	// of the elements `s[2]`, `s[3]`, and `s[4]`.
	l := s[2:5]
	fmt.Println("sl1:", l)

	// This slices up to (but excluding) `s[5]`.
	l = s[:5]
	fmt.Println("sl2:", l)

	// And this slices up from (and including) `s[2]`.
	l = s[2:]
	fmt.Println("sl3:", l)

	// We can declare and initialize a variable for slice
	// in a single line as well.
	t := []string{"g", "h", "i"}
	fmt.Println("dcl:", t)

	// The `slices` package contains a number of useful
	// utility functions for slices.
	t2 := []string{"g", "h", "i"}
	if slices.Equal(t, t2) {
		fmt.Println("t == t2")
	}

	// Slices can be composed into multi-dimensional data
	// structures. The length of the inner slices can
	// vary, unlike with multi-dimensional arrays.
	twoD := make([][]int, 3)
	for i := range 3 {
		innerLen := i + 1
		twoD[i] = make([]int, innerLen)
		for j := range innerLen {
			twoD[i][j] = i + j
		}
	}
	fmt.Println("2d: ", twoD)
}

func printSlice(s string, x []int) {
	fmt.Printf("%s len=%d cap=%d %v\n",
		s, len(x), cap(x), x)
}
