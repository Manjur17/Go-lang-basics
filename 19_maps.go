// _Maps_ are Go's built-in [associative data type](https://en.wikipedia.org/wiki/Associative_array)
// (sometimes called _hashes_ or _dicts_ in other languages).

package main

import (
	"fmt"
	"maps"
)

type Vertex struct {
	Lat, Long float64
}


func main() {
	//ways to declare a map
	var a map[string]Vertex //nil map of string to Vertex
	//a["Bell Labs"] = Vertex{40.68433, -74.39967} // panic: assignment to entry in nil map

	n := make(map[string]Vertex) // empty map of string to Vertex

	o := map[string]Vertex{ // map with initial values
		"Bell Labs": {40.68433, -74.39967},
		"Google":    {37.42202, -122.08408},
	}

	q := map[string]int{} // empty map of string to int
	q["foo"] = 1

	fmt.Println(a)
	fmt.Println(n)
	fmt.Println(o)
	fmt.Println(q)

	// To create an empty map, use the builtin `make`:
	// `make(map[key-type]val-type)`.
	m := make(map[string]int)

	// Set key/value pairs using typical `name[key] = val`
	// syntax.
	m["k1"] = 7
	m["k2"] = 13

	// Printing a map with e.g. `fmt.Println` will show all of
	// its key/value pairs.
	fmt.Println("map:", m)

	// Get a value for a key with `name[key]`.
	v1 := m["k1"]
	fmt.Println("v1:", v1)

	// If the key doesn't exist, the
	// [zero value](https://go.dev/ref/spec#The_zero_value) of the
	// value type is returned.
	v3 := m["k3"]
	fmt.Println("v3:", v3)

	// The builtin `len` returns the number of key/value
	// pairs when called on a map.
	fmt.Println("len:", len(m))

	// The builtin `delete` removes key/value pairs from a map.
	delete(m, "k2")
	fmt.Println("map:", m)

	// To remove *all* key/value pairs from a map, use
	// the `clear` builtin.
	clear(m)
	fmt.Println("map:", m)

	// The optional second return value when getting a
	// value from a map indicates if the key was present
	// in the map. This can be used to disambiguate
	// between missing keys and keys with zero values
	// like `0` or `""`. Here we didn't need the value
	// itself, so we ignored it with the _blank identifier_
	// `_`.
	_, ok := m["k2"]
	fmt.Println("ok:", ok)

	if v, ok := m["k1"]; ok {
		fmt.Println("v:", v)
	}else {
		fmt.Println("k1 not found")
	}

	//looping through a map with `range` returns two values
	// for each iteration: the key and the value.
	for k, v := range m {
		fmt.Println(k, v)
	}

	// If you only want the keys, you can use the blank
	// identifier `_` to ignore the values.
	for k := range m {
		fmt.Println("key:", k)
	}

	// You can also declare and initialize a new map in
	// the same line with this syntax.
	n2 := map[string]int{"foo": 1, "bar": 2}
	fmt.Println("map:", n2)

	// The `maps` package contains a number of useful
	// utility functions for maps.
	n3 := map[string]int{"foo": 1, "bar": 2}
	if maps.Equal(n2, n3) {
		fmt.Println("n2 == n3")
	}
}
