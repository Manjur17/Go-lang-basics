package main

import "fmt"

type Product struct {
	ID        int     `json:"id"`
	Name      string  `json:"name"`
	Discount  float64 `json:"discount,omitempty"` // Omitted from JSON if 0
	SecretKey string  `json:"-"`                  // Always ignored by JSON encoder
}

type Employee struct {
	ID        int
	Name      string
	Department string
	Active    bool
}

func main() {
	// 1. Named fields (Idiomatic — order doesn't matter, omitted fields get zero values)
	e1 := Employee{
		ID:     101,
		Name:   "Manjur",
		Active: true, // Department defaults to ""
	}

	s := e1.Name = "Manjur Ali" // Modifying the Name field of e1

	// 2. Zero-value initialization (All fields set to 0, "", false)
	var e2 Employee

	// 3. Pointer initialization (Common when structs will be mutated or shared)
	e3 := &Employee{ID: 102, Name: "Rohan"}

	// 4. Positional initialization (Avoid — breaks if struct fields are reordered)
	e4 := Employee{103, "Ananya", "Engineering", true}

	fmt.Println(e1, e2, e3, e4)
}
