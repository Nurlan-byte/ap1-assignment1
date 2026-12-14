package main

import (
	"fmt"
	"strings"
	"time"
)

type ByTitle []Item

func (s ByTitle) Len() int      { return len(s) }
func (s ByTitle) Swap(i, j int) { s[i], s[j] = s[j], s[i] }
func (s ByTitle) Less(i, j int) bool {
	return strings.ToLower(s[i].Title()) < strings.ToLower(s[j].Title())
}

func DueDate(it Item, borrowed time.Time) time.Time {
	return borrowed.AddDate(0, 0, it.LoanDays())
}

func Describe(it Item) string {
	switch v := it.(type) {
	case Book:
		return fmt.Sprintf("by %s, %d pages", v.author, v.pages)
	case Magazine:
		return fmt.Sprintf("issue %d", v.issue)
	case DVD:
		return fmt.Sprintf("%d min", v.minutes)
	default:
		return ""
	}
}
