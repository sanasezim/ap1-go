package catalog

import "strings"

func (c *Catalog) Rename(id int, title string) error {
	i, ok := c.byID[id]
	if !ok {
		return ErrNotFound
	}
	c.books[i].Title = title
	return nil
}

func (c *Catalog) Search(q string) []Book {
	q = strings.ToLower(q)
	var matches []Book
	for _, b := range c.books {
		if strings.Contains(strings.ToLower(b.Title), q) {
			matches = append(matches, b)
		}
	}
	return matches
}

func (c *Catalog) Remove(id int) error {
	i, ok := c.byID[id]
	if !ok {
		return ErrNotFound
	}
	delete(c.byID, id)
	c.books = append(c.books[:i], c.books[i+1:]...)
	for j := i; j < len(c.books); j++ {
		c.byID[c.books[j].ID] = j
	}
	return nil
}

type SliceCatalog struct{ books []Book }

func NewSliceCatalog(books []Book) *SliceCatalog {
	return &SliceCatalog{books: append([]Book(nil), books...)}
}
func (s *SliceCatalog) FindByID(id int) (Book, error) {
	for _, b := range s.books {
		if b.ID == id {
			return b, nil
		}
	}
	return Book{}, ErrNotFound
}

var _ Finder = (*SliceCatalog)(nil)
