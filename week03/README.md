# Week 03 — Concurrency in Go

Run these commands from week03 with Go 1.22 or newer. The two intentional race demos should exit with a warning.

## Self-study

Sample runs with Go 1.23.9 on Linux. Paths in the race report are shortened.

### `go run -race .`

```text
sequential: 325
channels:   325 <nil>
mutex:      325
all equal:  true
```

### `go run -race . -mode=racy`

```text
==================
WARNING: DATA RACE
Read at 0x00c0000bdf48 by goroutine 7:
  main.countRacy.func1()
      main.go:24 +0x13b

Previous write at 0x00c0000bdf48 by goroutine 9:
  main.countRacy.func1()
      main.go:24 +0x150

Goroutine 7 (running) created at:
  main.countRacy()
      main.go:20 +0xaf
  main.main()
      main.go:40 +0x17e

Goroutine 9 (finished) created at:
  main.countRacy()
      main.go:20 +0xaf
  main.main()
      main.go:40 +0x17e
==================
==================
WARNING: DATA RACE
Write at 0x00c0000bdf48 by goroutine 10:
  main.countRacy.func1()
      main.go:24 +0x150

Previous write at 0x00c0000bdf48 by goroutine 7:
  main.countRacy.func1()
      main.go:24 +0x150

Goroutine 10 (running) created at:
  main.countRacy()
      main.go:20 +0xaf
  main.main()
      main.go:40 +0x17e

Goroutine 7 (finished) created at:
  main.countRacy()
      main.go:20 +0xaf
  main.main()
      main.go:40 +0x17e
==================
racy: 325
Found 2 data race(s)
exit status 66
```

### `go run . -mode=cancel`

```text
counted before stop: true
error: context canceled
all workers exited: true
```

The producer closes jobs when it finishes sending books or receives a cancellation signal. The coordinator waits for all workers before closing results so that nobody sends to a closed channel. The mutex protects the read and write in total++, which can otherwise overlap even when the final number looks correct. Workers check the context after receiving a book and listen to ctx.Done() while sending a result. They also exit when the producer closes jobs.

## Basic · B1–B4

Run `go run ./basic -nowait` and then `go run ./basic`.

- B1. Without Wait, main can exit before any greetings appear. With Wait, all five appear in any order.
- B2. The output is `10 20 0 false` because both buffered numbers are read before the final empty receive.
- B3. A buffer lets the send finish immediately. A separate sender also lets main reach the receive.
- B4. Each goroutine writes to its own index, preserving input order.

## Intermediate · I1–I4

Run `go run -race ./intermediate -racy` for the unsafe append, then `go run -race ./intermediate` for the fixed version.

- I1. The only slot fills immediately, giving queued 1, full 2, full 3.
- I2. The first receive returns ready. The second times out.
- I3. Concurrent appends can overwrite the same slice header or backing array. The mutex serializes the appends.
- I4. Only main writes the map. Workers send years through a channel.

## Advanced · A1–A4

Run `go run ./advanced` to measure time and `go run -race ./advanced` to check the local totals. Sample timings vary by machine.

```text
A1: {After2000:325 Before1970:272}
A2 partial: 0 error: context deadline exceeded all workers exited: true
A3 sequential: 328942 1.257109ms
A3 channels: 328942 255.540319ms <nil>
A3 mutex: 328942 4.792244ms
all equal: true
A4 local matches sequential: true
```

A1 counts both groups in one pass. In A2 the deadline is shorter than one simulated processing step. In A3 the sequential loop was fastest because a year comparison is cheap and channel transfers or locks add overhead. A4 reduces result traffic to one subtotal per worker.
