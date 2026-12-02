package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func check(ok bool) {
	if !ok {
		panic("unexpected result")
	}
}
func main() {
	s := "Aé世"
	check(len(s) == 6 && utf8.RuneCountInString(s) == 3)
	offsets := []int{}
	for i, r := range s {
		offsets = append(offsets, i)
		fmt.Printf("%d: %U\n", i, r)
	}
	check(fmt.Sprint(offsets) == "[0 1 3]")
	check(!utf8.ValidString(s[:2]))
	b := []byte(s)
	b[0] = 'B'
	check(s == "Aé世")
	frozen := string(b)
	b[0] = 'C'
	check(frozen == "Bé世")
	bad := string([]byte{0xff})
	check(!utf8.ValidString(bad))
	r, n := utf8.DecodeRuneInString(bad)
	check(r == utf8.RuneError && n == 1)
	r, n = utf8.DecodeRuneInString("�")
	check(r == utf8.RuneError && n == 3)
	check("é" != "e\u0301")
	check(utf8.RuneCountInString("e\u0301") == 2)
	check(strings.ToUpper("é") == "É")
	check(string(65) == "A")
	fmt.Println("All checks passed")
}
