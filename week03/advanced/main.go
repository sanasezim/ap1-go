package main

import (
	"batchapp/batch"
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"
)

type Counts struct{ After2000, Before1970 int }

// A1 and A4 share the producer and coordinator.
func pool(books []batch.Book, worker func(<-chan batch.Book, chan<- Counts)) Counts {
	jobs := make(chan batch.Book)
	results := make(chan Counts)
	var wg sync.WaitGroup
	wg.Add(4)
	for range 4 {
		go func() { defer wg.Done(); worker(jobs, results) }()
	}
	go func() {
		for _, b := range books {
			jobs <- b
		}
		close(jobs)
	}()
	go func() { wg.Wait(); close(results) }()
	var total Counts
	for r := range results {
		total.After2000 += r.After2000
		total.Before1970 += r.Before1970
	}
	return total
}

func CountChannels(books []batch.Book) Counts {
	return pool(books, func(jobs <-chan batch.Book, results chan<- Counts) {
		for b := range jobs {
			if b.Year > 2000 {
				results <- Counts{After2000: 1}
			}
			if b.Year < 1970 {
				results <- Counts{Before1970: 1}
			}
		}
	})
}

func countLocal(books []batch.Book) int {
	return pool(books, func(jobs <-chan batch.Book, results chan<- Counts) {
		n := 0
		for b := range jobs {
			if b.Year > 2000 {
				n++
			}
		}
		results <- Counts{After2000: n}
	}).After2000
}

func main() {
	books := batch.Generate(1000)
	fmt.Printf("A1: %+v\n", CountChannels(books))
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithTimeout(context.Background(), time.Microsecond)
	defer cancel()
	n, err := batch.CountWithDelay(ctx, books, 2000, 4, time.Millisecond)
	time.Sleep(10 * time.Millisecond)
	fmt.Println("A2 partial:", n, "error:", err, "all workers exited:", before == runtime.NumGoroutine())

	books = batch.Generate(1000000)
	start := time.Now()
	seq := batch.CountSequential(books, 2000)
	fmt.Println("A3 sequential:", seq, time.Since(start))
	start = time.Now()
	ch, err := batch.CountChannels(context.Background(), books, 2000, 4)
	fmt.Println("A3 channels:", ch, time.Since(start), err)
	start = time.Now()
	mu := batch.CountMutex(books, 2000, 4)
	fmt.Println("A3 mutex:", mu, time.Since(start))
	fmt.Println("all equal:", seq == ch && ch == mu && err == nil)
	fmt.Println("A4 local matches sequential:", countLocal(books) == seq)
}
