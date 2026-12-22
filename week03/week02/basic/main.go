package main

import (
	"catalogapp/catalog"
	"fmt"
)

type Member struct {
	ID          int
	Name, Email string
}

func main() {
	first := Member{ID: 1, Name: "Amir", Email: "amir@example.com"}
	var second Member
	second.ID = 2
	second.Name = "Ali"
	second.Email = "ali@example.com"
	fmt.Printf("%+v\n%+v\n", first, second)

	s := make([]int, 0, 3)
	s = append(s, 1, 2)
	t := append(s, 3)
	u := append(t, 4)
	fmt.Println(len(s), cap(s), len(t), cap(t), len(u), cap(u))

	scores := map[string]int{"aigerim": 0, "daniyar": 85}
	for _, name := range []string{"aigerim", "daniyar", "timur"} {
		score, ok := scores[name]
		switch {
		case !ok:
			fmt.Println(name, "no such student")
		case score == 0:
			fmt.Println(name, "score 0 (present)")
		default:
			fmt.Println(name, "score", score)
		}
	}

	books := []catalog.Book{{Year: 2022}, {Year: 2015}, {Year: 2022}}
	counts := make(map[int]int)
	for _, b := range books {
		counts[b.Year]++
	}
	fmt.Println("Books from 2022:", counts[2022])
}
