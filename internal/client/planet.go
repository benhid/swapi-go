package client

import (
	"context"
	"sort"
	"strings"
	"time"
)

// Planet represents a Star Wars planet.
type Planet struct {
	Name           string    `json:"name"`
	RotationPeriod string    `json:"rotation_period"`
	OrbitalPeriod  string    `json:"orbital_period"`
	Diameter       string    `json:"diameter"`
	Climate        string    `json:"climate"`
	Gravity        string    `json:"gravity"`
	Terrain        string    `json:"terrain"`
	Population     string    `json:"population"`
	Created        time.Time `json:"created"`
	URL            string    `json:"url"`
}

// GetName returns the name of the Planet.
func (p Planet) GetName() string {
	return p.Name
}

// GetCreated returns the creation time of the Planet.
func (p Planet) GetCreated() time.Time {
	return p.Created
}

// FetchPlanets fetches and caches all planet data.
func (c *Client) FetchPlanets(ctx context.Context) error {
	pls, err := fetchAll[Planet](ctx, c.client, c.baseURL+"/planets/")
	if err != nil {
		return err
	}
	c.mu.Lock()
	c.planets = pls
	c.lastUpdate = time.Now()
	c.mu.Unlock()
	return nil
}

// sortAndPaginatePlanets filters, sorts and paginates planets.
func sortAndPaginatePlanets(items []Planet, q QueryOptions) ([]Planet, int) {
	// Filter
	if q.Search != "" {
		needle := strings.ToLower(q.Search)
		filtered := make([]Planet, 0, len(items))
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

	if q.Limit <= 0 {
		q.Limit = 15
	}
	if q.Page <= 0 {
		q.Page = 1
	}

	// Pagination
	total := len(items)
	start := (q.Page - 1) * q.Limit
	if start >= total {
		return []Planet{}, total
	}
	end := start + q.Limit
	if end > total {
		end = total
	}
	return items[start:end], total
}

// ListPlanets returns filtered/sorted/paginated planets.
func (c *Client) ListPlanets(q QueryOptions) ([]Planet, int, error) {
	c.mu.RLock()
	items := make([]Planet, len(c.planets))
	copy(items, c.planets)
	c.mu.RUnlock()

	list, total := sortAndPaginatePlanets(items, q)
	return list, total, nil
}
