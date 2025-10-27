package client

import (
	"strings"
	"time"
)

type Sortable interface {
	GetName() string
	GetCreated() time.Time
}

// SortStrategy defines a strategy for comparing two data values.
type SortStrategy interface {
	Less(a, b Sortable) bool
}

type SortByName struct{}

func (SortByName) Less(a, b Sortable) bool {
	return strings.ToLower(a.GetName()) < strings.ToLower(b.GetName())
}

type SortByCreated struct{}

func (SortByCreated) Less(a, b Sortable) bool {
	return a.GetCreated().Before(b.GetCreated())
}

var sorters = map[string]SortStrategy{
	"name":    SortByName{},
	"created": SortByCreated{},
}
