package main

import (
	"fmt"
	"my-go-app/calculator"
	"math/rand"
)

func main(){
	var result int = calculator.Add(5, 3)
	res := calculator.Subtract(20, 10)
	fmt.Println("The result of addition is:", result, res)
	fmt.Println("Random number:", rand.Intn(100))
}