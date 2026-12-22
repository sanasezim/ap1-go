package main

import (
	"batchapp/batch"
	"context"
	"flag"
	"fmt"
	"runtime"
	"sync"
	"time"
)

// Intentionally unsafe for step 7.7 only.
func countRacy(books []batch.Book, after, workers int) int {
	total := 0
	var wg sync.WaitGroup
	for i := range workers {
		part := books[i*len(books)/workers : (i+1)*len(books)/workers]
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, b := range part {
				if b.Year > after {
					total++ // DATA RACE
				}
			}
		}()
	}
	wg.Wait()
	return total
}

func main() {
	mode := flag.String("mode", "all", "all | racy | cancel")
	flag.Parse()
	books := batch.Generate(1000)
	ctx := context.Background()
	switch *mode {
	case "racy":
		fmt.Println("racy:", countRacy(books, 2000, 4))
	case "cancel":
		before := runtime.NumGoroutine()
		ctx, cancel := context.WithCancel(ctx)
		cancel()
		n, err := batch.CountChannels(ctx, books, 2000, 4)
		time.Sleep(10 * time.Millisecond)
		fmt.Println("counted before stop:", n < 325)
		fmt.Println("error:", err)
		fmt.Println("all workers exited:", before == runtime.NumGoroutine())
	default:
		seq := batch.CountSequential(books, 2000)
		ch, err := batch.CountChannels(ctx, books, 2000, 4)
		mu := batch.CountMutex(books, 2000, 4)
		fmt.Println("sequential:", seq)
		fmt.Println("channels:  ", ch, err)
		fmt.Println("mutex:     ", mu)
		fmt.Println("all equal: ", err == nil && seq == ch && ch == mu)
	}
}
