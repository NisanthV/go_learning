package main

import (
	"fmt"
	"math"
)

func main() {
	var a = 1
	var b int = 'a'

	var c = a + b
	
	var d float64 = 5.0

	fmt.Println(findSqrtRoot(d))

	fmt.Print(c)
}

func findSqrtRoot(x float64) (rootValue float64) {
	rootValue = math.Sqrt(x)
	return
}