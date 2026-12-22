package batch

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Book struct {
	ID    int
	Title string
	Year  int
}

func Generate(n int) []Book {
	books := make([]Book, n)
	for i := range books {
		books[i] = Book{i + 1, fmt.Sprintf("Book %d", i+1), 1950 + i%76}
	}
	return books
}
func CountSequential(books []Book, after int) int {
	total := 0
	for _, b := range books {
		if b.Year > after {
			total++
		}
	}
	return total
}

func CountChannels(ctx context.Context, books []Book, after, workers int) (int, error) {
	return CountWithDelay(ctx, books, after, workers, 0)
}

// CountWithDelay also supports the slow workers in A2.
func CountWithDelay(ctx context.Context, books []Book, after, workers int, delay time.Duration) (int, error) {
	if workers < 1 {
		return 0, fmt.Errorf("workers must be positive")
	}
	jobs := make(chan Book)
	results := make(chan int)
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for b := range jobs {
				if delay > 0 {
					time.Sleep(delay)
				}
				if ctx.Err() != nil {
					return
				}
				if b.Year > after {
					select {
					case results <- 1:
					case <-ctx.Done():
						return
					}
				}
			}
		}()
	}
	go func() { wg.Wait(); close(results) }()
	go func() {
		defer close(jobs)
		for _, b := range books {
			select {
			case jobs <- b:
			case <-ctx.Done():
				return
			}
		}
	}()
	total := 0
	for r := range results {
		total += r
	}
	return total, ctx.Err()
}

func CountMutex(books []Book, after, workers int) int {
	var wg sync.WaitGroup
	var mu sync.Mutex
	total := 0
	workers = max(1, workers)
	for i := range workers {
		part := books[i*len(books)/workers : (i+1)*len(books)/workers]
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, b := range part {
				if b.Year > after {
					mu.Lock()
					total++
					mu.Unlock()
				}
			}
		}()
	}
	wg.Wait()
	return total
}
