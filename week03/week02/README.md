# Week 02 — Book Catalog

The slice keeps books in the order they were added. The map links each ID to a slice position, so finding a book takes constant time on average. Rename changes only the title in the slice because the map stores no copy of the book. After a removal, the catalog updates the positions of the books that shifted left.

## go run .

```text
error: add 1: duplicate book ID
books in catalog: 2
1 #1 The Go Programming Language — Donovan & Kernighan (2015)
2 #2 Let's Go — Alex Edwards (2022)
found: #2 Let's Go — Alex Edwards (2022)
not found: 42
find 42: book not found
true
found: #7 Test Book — Nobody (2000)
```

## Exercises

- `go run ./basic` — B1–B4. B2 prediction: 2 3 3 3 4 6. The final capacity may vary with the Go implementation.
- `go run ./intermediate` — I1–I4. A pointer receiver saves the new slice header. I3 prints [1 2 99 4] because both slices share an array. The empty finder prints "not found: 42".
- `go run ./advanced` — A1–A4. For repeated ID lookups among 100,000 books, Catalog is usually faster because it uses a map. SliceCatalog may check all 100,000 books in a single search.

```text
found: #1 The Go Programming Language — Alan Donovan (2015)
Search: [#1 The Go Programming Language — Alan Donovan (2015) #3 Let's Go — Alex Edwards (2022)]
not found: 2
found: #3 Let's Go — Alex Edwards (2022)
found: #3 Let's Go — Alex Edwards (2022)
not found: 42
```
