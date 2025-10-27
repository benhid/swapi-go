package client

import (
	"context"
	"sort"
	"strings"
	"time"
)

// Person represents a Star Wars character.
type Person struct {
	Name      string    `json:"name"`
	Height    string    `json:"height"`
	Mass      string    `json:"mass"`
	HairColor string    `json:"hair_color"`
	SkinColor string    `json:"skin_color"`
	EyeColor  string    `json:"eye_color"`
	BirthYear string    `json:"birth_year"`
	Gender    string    `json:"gender"`
	Created   time.Time `json:"created"`
	URL       string    `json:"url"`
}

// GetName returns the name of the Person.
func (p Person) GetName() string {
	return p.Name
}

// GetCreated returns the creation time of the Person.
func (p Person) GetCreated() time.Time {
	return p.Created
}

// FetchPeople fetches and caches all people data.
func (c *Client) FetchPeople(ctx context.Context) error {
	ppl, err := fetchAll[Person](ctx, c.client, c.baseURL+"/people/")
	if err != nil {
		return err
	}
	c.mu.Lock()
	c.people = ppl
	c.lastUpdate = time.Now()
	c.mu.Unlock()
	return nil
}

// sortAndPaginatePeople filters, sorts and paginates people.
func sortAndPaginatePeople(items []Person, q QueryOptions) ([]Person, int) {
	// Filter
	if q.Search != "" {
		needle := strings.ToLower(q.Search)
		filtered := make([]Person, 0, len(items))
		for _, p := range items {
			if strings.Contains(strings.ToLower(p.Name), needle) {
				filtered = append(filtered, p)
			}
		}
		items = filtered
	}

	// Sort
	if sorter, ok := sorters[q.SortBy]; ok {
		sort.SliceStable(items, func(i, j int) bool {
			less := sorter.Less(items[i], items[j])
			if q.Order == "desc" {
				return !less
			}
			return less
		})
	}

	// Pagination
	if q.Limit <= 0 {
		q.Limit = 15
	}
	if q.Page <= 0 {
		q.Page = 1
	}

	total := len(items)
	start := (q.Page - 1) * q.Limit
	if start >= total {
		return []Person{}, total
	}
	end := start + q.Limit
	if end > total {
		end = total
	}
	return items[start:end], total
}

// ListPeople returns filtered/sorted/paginated people.
func (c *Client) ListPeople(q QueryOptions) ([]Person, int, error) {
	c.mu.RLock()
	items := make([]Person, len(c.people))
	copy(items, c.people)
	c.mu.RUnlock()
	list, total := sortAndPaginatePeople(items, q)
	return list, total, nil
}
