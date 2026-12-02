package main

import "fmt"

type Profile struct {
    Name string
    Score int
}

type Group struct {
    Name string
    Members []string
}

func raiseScore(p Profile) {
    p.Score++ // modifies only a parameter copy
}

func changeFirst(xs []int) {
    xs[0] = 99 // the copied slice still refers to the same elements
}

func main() {
    a := 10
    b := a
    b = 20
    fmt.Println("numbers:", a, b) // 10 20

    p := Profile{"Ada", 10}
    q := p
    q.Score = 20
    raiseScore(p)
    fmt.Println("structs:", p.Score, q.Score) // 10 20

    original := [2]int{1, 2}
    copied := original
    copied[0] = 9
    fmt.Println("arrays:", original, copied) // [1 2] [9 2]

    values := []int{1, 2, 3}
    alias := values
    alias[0] = 7
    changeFirst(values)
    fmt.Println("slices:", values, alias) // [99 2 3] [99 2 3]

    m := map[string]int{"red": 1}
    n := m
    n["red"] = 2
    fmt.Println("maps:", m["red"], n["red"]) // 2 2

    team := Group{"Core", []string{"Ada", "Lin"}}
    other := team
    other.Name = "Support"
    other.Members[0] = "Grace"
    fmt.Println("nested:", team.Name, team.Members[0], other.Name) // Core Grace Support

    // Explicitly duplicate slice elements when independent storage is needed.
    independent := append([]int(nil), values...)
    independent[0] = 123
    fmt.Println("independent:", values[0], independent[0]) // 99 123
}
