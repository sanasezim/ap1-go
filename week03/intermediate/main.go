package main

import (
	"batchapp/batch"
	"flag"
	"fmt"
	"sync"
	"time"
)

// I2
func firstOrTimeout(ch <-chan string, d time.Duration) (string, error) {
	select {
	case s, ok := <-ch:
		if !ok {
			return "", fmt.Errorf("channel closed")
		}
		return s, nil
	case <-time.After(d):
		return "", fmt.Errorf("timeout")
	}
}

// I3
func titles(books []batch.Book, racy bool) []string {
	var out []string
	var wg sync.WaitGroup
	var mu sync.Mutex
	for _, b := range books {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if racy {
				out = append(out, b.Title)
				return
			} // intentionally unsafe demo
			mu.Lock()
			out = append(out, b.Title)
			mu.Unlock()
		}()
	}
	wg.Wait()
	return out
}

// I4
func years(books []batch.Book) <-chan int {
	jobs := make(chan batch.Book)
	results := make(chan int)
	var wg sync.WaitGroup
	wg.Add(4)
	for range 4 {
		go func() {
			defer wg.Done()
			for b := range jobs {
				if b.Year > 2000 {
					results <- b.Year
				}
			}
		}()
	}
	go func() {
		for _, b := range books {
			jobs <- b
		}
		close(jobs)
	}()
	go func() { wg.Wait(); close(results) }()
	return results
}
func main() {
	racy := flag.Bool("racy", false, "I3 unsafe append")
	flag.Parse()
	books := batch.Generate(1000)
	if *racy {
		fmt.Println(len(titles(books[:20], true)))
		return
	}
	// I1
	jobs := make(chan int, 1)
	for i := 1; i <= 3; i++ {
		select {
		case jobs <- i:
			fmt.Println("queued", i)
		default:
			fmt.Println("full", i)
		}
	}
	ch := make(chan string, 1)
	ch <- "ready"
	fmt.Println(firstOrTimeout(ch, time.Second))
	fmt.Println(firstOrTimeout(ch, time.Millisecond))
	fmt.Println("titles:", len(titles(books, false)))
	counts := make(map[int]int)
	for year := range years(books) {
		counts[year]++
	}
	fmt.Println(counts)
}
