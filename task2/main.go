package main

import (
	"fmt"
	"sort"
	"time"
)

func main() {
	items := []Item{
		Book{id: "B-1", title: "The Gopher's Handbook", author: "A. Gopher", pages: 352},
		Book{id: "B-2", title: "web Apps with Gin", author: "D. Coder", pages: 280},
		Magazine{id: "M-3", title: "Algorithms Today", issue: 7},
		Magazine{id: "M-7", title: "Go Monthly", issue: 42},
		DVD{id: "D-1", title: "Gophers in Space", minutes: 95},
	}

	sort.Sort(ByTitle(items))

	borrowed := time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC)
	for _, it := range items {
		due := DueDate(it, borrowed).Format("02 Jan 2006")
		fmt.Printf("%-4s %-22s %-26s due %s\n", it.ID(), it.Title(), Describe(it), due)
	}

	fmt.Println(items[0])
	fmt.Println(items[2])
}
