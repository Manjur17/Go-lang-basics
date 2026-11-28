package main

import "fmt"

type User struct {
	Age int
}

func main() {

	users := map[string]User{"u1": {Age: 25}}

	// users["u1"].Age = 26 // COMPILE ERROR: cannot assign to struct field in map

	// Fix A: Reassign the whole struct
	u := users["u1"]
	u.Age = 26
	users["u1"] = u

	// Fix B: Store struct pointers in the map (most common)
	ptrUsers := map[string]*User{"u1": {Age: 25}}
	ptrUsers["u1"].Age = 26 // Works!
	fmt.Println(ptrUsers["u1"].Age) // 26
}
