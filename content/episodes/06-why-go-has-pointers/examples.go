package main

import "fmt"

type Counter struct{ Value int }

func incrementCopy(n int)     { n++ }
func incrementPointed(n *int) { *n++ }
func redirectLocal(p *int) {
	other := 100
	p = &other
	*p++
}

func (c Counter) Read() int { return c.Value }
func (c *Counter) Add()     { c.Value++ }

type Bucket struct{ Items []int }

func (b Bucket) ChangeFirst() { b.Items[0] = 99 }

func main() {
	n := 3
	incrementCopy(n)
	fmt.Println("copy:", n)
	incrementPointed(&n)
	fmt.Println("pointer:", n)
	p := &n
	redirectLocal(p)
	fmt.Println("redirect:", *p)

	c := Counter{Value: 5}
	c.Add() // address automatically taken because c is addressable
	fmt.Println("receiver:", c.Read())
	b := Bucket{Items: []int{1, 2}}
	b.ChangeFirst()
	fmt.Println("slice field:", b.Items[0])
}
