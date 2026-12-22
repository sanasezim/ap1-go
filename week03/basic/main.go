package main

import (
	"flag"
	"fmt"
	"sync"
)

// B4
func squares(nums []int) []int {
	res := make([]int, len(nums))
	var wg sync.WaitGroup
	for i, n := range nums {
		wg.Add(1)
		go func() { defer wg.Done(); res[i] = n * n }()
	}
	wg.Wait()
	return res
}
func main() {
	noWait := flag.Bool("nowait", false, "B1 without waiting")
	flag.Parse()
	var wg sync.WaitGroup
	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); fmt.Println("hello", i) }()
	}
	if *noWait {
		return
	}
	wg.Wait()
	// B2
	ch := make(chan int, 2)
	ch <- 10
	ch <- 20
	close(ch)
	for v := range ch {
		fmt.Print(v, " ")
	}
	v, ok := <-ch
	fmt.Println(v, ok)
	// B3
	buffered := make(chan string, 1)
	buffered <- "ping"
	fmt.Println(<-buffered)
	unbuffered := make(chan string)
	go func() { unbuffered <- "ping" }()
	fmt.Println(<-unbuffered)
	fmt.Println(squares([]int{3, 1, 4, 2}))
}
