package main

import (
	"fmt"
	"os"
	"sync"
	"time"
)

func work(name string) {
	time.Sleep(20 * time.Millisecond)
	fmt.Println("finished", name)
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "early" {
		never := make(chan struct{})
		go func() { <-never; fmt.Println("unreachable") }()
		fmt.Println("main returns")
		return
	}
	var wg sync.WaitGroup
	for _, name := range []string{"catalog", "inventory"} {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			work(name)
		}(name)
	}
	wg.Wait()
	fmt.Println("all finished")
}
