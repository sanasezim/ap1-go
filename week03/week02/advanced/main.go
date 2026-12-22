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

func main() {
	c := catalog.New()
	for _, b := range []catalog.Book{
		{ID: 1, Title: "Go", Author: "Alan Donovan", Year: 2015},
		{ID: 2, Title: "Dune", Author: "Frank Herbert", Year: 1965},
		{ID: 3, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
	} {
		if err := c.Add(b); err != nil {
			panic(err)
		}
	}
	if err := c.Rename(1, "The Go Programming Language"); err != nil {
		panic(err)
	}
	show(c, 1)
	fmt.Println("Search:", c.Search("gO"))
	if err := c.Remove(2); err != nil {
		panic(err)
	}
	show(c, 2)
	show(c, 3)
	s := catalog.NewSliceCatalog(c.All())
	show(s, 3)
	show(s, 42)
}
