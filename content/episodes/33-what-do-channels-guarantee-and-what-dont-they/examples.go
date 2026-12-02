package main

import (
	"fmt"
	"os"
	"sync"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "deadlock" {
		c := make(chan int)
		c <- 7
		fmt.Println(<-c)
		return
	}
	c := make(chan int, 2)
	c <- 0
	c <- 7
	close(c)
	for i := 0; i < 3; i++ {
		v, ok := <-c
		fmt.Println(v, ok)
	}
	jobs := make(chan int)
	results := make(chan int)
	var wg sync.WaitGroup
	go func() {
		defer close(jobs)
		for _, n := range []int{1, 2, 3} {
			jobs <- n
		}
	}()
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := range jobs {
				results <- n * n
			}
		}()
	}
	go func() { wg.Wait(); close(results) }()
	sum := 0
	for n := range results {
		sum += n
	}
	fmt.Println("sum", sum)
}
