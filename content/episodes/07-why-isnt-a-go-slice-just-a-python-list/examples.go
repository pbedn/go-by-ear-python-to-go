package main

import "fmt"

func check(ok bool) {
	if !ok {
		panic("unexpected behavior")
	}
}
func add(s []int) []int { s[0] = 9; return append(s, 30) }
func main() {
	a := make([]int, 2, 4)
	a[0], a[1] = 10, 20
	b := a
	b[0] = 11
	check(a[0] == 11)
	b = append(b, 30)
	check(len(a) == 2 && len(b) == 3 && a[:3][2] == 30)
	c := append(a, 40)
	check(b[2] == 40 && c[2] == 40)
	d := []int{10, 20}
	e := append(d, 30)
	e[0] = 99
	check(d[0] == 10 && e[0] == 99)
	f := make([]int, len(a))
	copy(f, a)
	f[0] = 100
	check(a[0] == 11)
	g := append(a[:len(a):len(a)], 50)
	g[0] = 200
	check(a[0] == 11)
	h := make([]int, 2, 3)
	h[0], h[1] = 10, 20
	i := add(h)
	check(h[0] == 9 && len(h) == 2 && len(i) == 3 && h[:3][2] == 30)
	fmt.Println("All slice checks passed")
}
