package main

import (
	"bytes"
	"fmt"
	"time"
)

type Counter struct{ n int }

func (c Counter) Count() int    { return c.n }
func (c Counter) Next() Counter { c.n++; return c }
func (c *Counter) Increment()   { c.n++ }

type Samples struct{ values []int }

func (s Samples) SetFirst(n int) { s.values[0] = n }

type incrementer interface{ Increment() }

var _ incrementer = (*Counter)(nil)

func main() {
	var original Counter
	copy := original
	copy.Increment()
	fmt.Println("independent:", original.Count(), copy.Count())
	next := copy.Next()
	fmt.Println("returned value:", copy.Count(), next.Count())
	shared := &original
	shared.Increment()
	fmt.Println("shared:", original.Count(), shared.Count())
	s := Samples{values: []int{10, 20}}
	other := s
	other.SetFirst(99)
	fmt.Println("slice alias:", s.values[0], other.values[0])
	var b bytes.Buffer
	b.WriteString("hello")
	fmt.Println("buffer:", b.String())
	fmt.Println("duration:", (2 * time.Second).Seconds())
}
