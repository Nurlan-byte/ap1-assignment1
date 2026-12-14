package main

import "fmt"

type Item interface {
	ID() string
	Title() string
	LoanDays() int
}

type Book struct {
	id, title, author string
	pages             int
}

type Magazine struct {
	id, title string
	issue     int
}

type DVD struct {
	id, title string
	minutes   int
}

func (b Book) ID() string    { return b.id }
func (b Book) Title() string { return b.title }
func (b Book) LoanDays() int { return 21 }
func (b Book) String() string {
	return fmt.Sprintf("Book %s %q", b.id, b.title)
}

func (m Magazine) ID() string    { return m.id }
func (m Magazine) Title() string { return m.title }
func (m Magazine) LoanDays() int { return 7 }
func (m Magazine) String() string {
	return fmt.Sprintf("Magazine %s %q", m.id, m.title)
}

func (d DVD) ID() string    { return d.id }
func (d DVD) Title() string { return d.title }
func (d DVD) LoanDays() int { return 3 }
func (d DVD) String() string {
	return fmt.Sprintf("DVD %s %q", d.id, d.title)
}
