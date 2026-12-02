package main

import "fmt"

type Celsius float64
type Fahrenheit float64

type Config struct {
	Retries int
	Verbose bool
	Label   string
}

func addTax(price float64, rate float64) float64 {
	return price * (1 + rate)
}

func main() {
	count := 3 // inferred int
	count = 4  // allowed
	fmt.Println("count:", count)
	// count = "four"  // compile error: string not assignable to int

	var retries int  // zero value: 0
	var ready bool   // zero value: false
	var title string // zero value: ""
	fmt.Printf("values: %d %t %q\n", retries, ready, title)

	total := addTax(100, 0.2)
	fmt.Printf("total: %.0f\n", total)

	var a int = 7
	var b int64 = 9
	// fmt.Println(a + b) // compile error: mismatched types
	fmt.Println("sum:", int64(a)+b)

	var c Celsius = 20
	var f Fahrenheit = 68
	// fmt.Println(c + f) // compile error: distinct defined types
	fmt.Println("temperatures:", c, f)

	var cfg Config
	fmt.Printf("config: %+v\n", cfg)

	ratio := 3 / 2 // integer division
	fmt.Println("ratio:", ratio)
	fmt.Println("float ratio:", float64(3)/2)
}
