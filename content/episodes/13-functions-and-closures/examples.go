package main

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
)

func counter() func() int {
	n := 0
	return func() int { n++; return n }
}

func above(minimum int) func(int) bool {
	return func(n int) bool { return n > minimum }
}

func filter(values []int, keep func(int) bool) []int {
	var result []int
	for _, n := range values {
		if keep(n) {
			result = append(result, n)
		}
	}
	return result
}

func main() {
	n, err := strconv.Atoi("42")
	fmt.Println("parse:", n, err == nil)
	_, err = strconv.Atoi("bad")
	fmt.Println("invalid:", err != nil)
	a := counter()
	b := counter()
	alias := a
	fmt.Println("counters:", a(), a(), b(), alias())
	limit := 10
	keep := func(n int) bool { return n > limit }
	fmt.Println("before:", keep(15))
	limit = 20
	fmt.Println("after:", keep(15))
	var fresh, reused []func() int
	for _, n := range []int{1, 2, 3} {
		fresh = append(fresh, func() int { return n })
	}
	var n2 int
	for _, n2 = range []int{1, 2, 3} {
		reused = append(reused, func() int { return n2 })
	}
	fmt.Println("fresh:", fresh[0](), fresh[1](), fresh[2]())
	fmt.Println("reused:", reused[0](), reused[1](), reused[2]())
	fmt.Println("filter:", filter([]int{5, 15, 25}, above(10)))
	type record struct {
		Name string
		Size int
	}
	records := []record{{"large", 20}, {"small", 5}}
	slices.SortFunc(records, func(a, b record) int { return cmp.Compare(a.Size, b.Size) })
	fmt.Println("sort:", records)
}
