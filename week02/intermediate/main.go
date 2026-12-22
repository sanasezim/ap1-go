package main

import (
	"catalogapp/catalog"
	"errors"
	"fmt"
)

func show(f catalog.Finder, id int) {
	b, err := f.FindByID(id)
	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("not found:", id)
		return
	}
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("found:", b)
}

type Shelf struct{ titles []string }

func (s *Shelf) Add(t string) { s.titles = append(s.titles, t) }

func byAuthor(books []catalog.Book) map[string][]catalog.Book {
	groups := make(map[string][]catalog.Book)
	for _, b := range books {
		groups[b.Author] = append(groups[b.Author], b)
	}
	return groups
}

type emptyFinder struct{}

func (emptyFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{}, catalog.ErrNotFound
}

func main() {
	sh := Shelf{}
	sh.Add("Go")
	fmt.Println(len(sh.titles))
	books := []catalog.Book{
		{Title: "1984", Author: "George Orwell"},
		{Title: "Dune", Author: "Frank Herbert"},
		{Title: "Animal Farm", Author: "George Orwell"},
	}
	for _, b := range byAuthor(books)["George Orwell"] {
		fmt.Println(b.Title)
	}
	nums := []int{1, 2, 3, 4}
	a := nums[:2]
	a = append(a, 99)
	fmt.Println(nums)
	show(emptyFinder{}, 42)
}
