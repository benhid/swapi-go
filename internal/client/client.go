package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// SwapiClient defines the interface for the SWAPI client.
type SwapiClient interface {
	ListPeople(q QueryOptions) ([]Person, int, error)
	ListPlanets(q QueryOptions) ([]Planet, int, error)
	GetLastUpdate() time.Time
}

// Client provides methods to fetch and cache SWAPI data.
type Client struct {
	baseURL    string
	client     *http.Client
	mu         sync.RWMutex
	refreshMu  sync.Mutex
	people     []Person
	planets    []Planet
	lastUpdate time.Time
}

func NewClient(baseURL string) (*Client, error) {
	if _, err := url.ParseRequestURI(baseURL); err != nil {
		return nil, fmt.Errorf("invalid base URL: %w", err)
	}
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}, nil
}

// GetLastUpdate returns the last cache update.
func (c *Client) GetLastUpdate() time.Time {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.lastUpdate
}

// FetchAll fetches all data from SWAPI.
func (c *Client) FetchAll(ctx context.Context) error {
	var wg sync.WaitGroup
	errs := make(chan error, 2)

	wg.Add(2)
	go func() {
		defer wg.Done()
		if err := c.FetchPeople(ctx); err != nil {
			errs <- fmt.Errorf("people: %w", err)
		}
	}()
	go func() {
		defer wg.Done()
		if err := c.FetchPlanets(ctx); err != nil {
			errs <- fmt.Errorf("planets: %w", err)
		}
	}()

	wg.Wait()
	close(errs)
	for err := range errs {
		return err // return first error found
	}
	return nil
}

// Refresh triggers a safe periodic reload from SWAPI.
func (c *Client) Refresh(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		return
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				c.safeRefresh(ctx)
			case <-ctx.Done():
				log.Println("Auto-refresh stopped (context canceled)")
				return
			}
		}
	}()
}

// safeRefresh ensures that only one refresh runs at a time.
func (c *Client) safeRefresh(ctx context.Context) {
	c.refreshMu.Lock()
	defer c.refreshMu.Unlock()

	refreshCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if err := c.FetchAll(refreshCtx); err != nil {
		log.Printf("Cache refresh failed: %v", err)
		return
	}

	log.Println("Cache successfully refreshed")
}

// fetchAll is a generic SWAPI pagination fetcher.
// T must be a struct type matching the SWAPI "results" structure.
func fetchAll[T any](ctx context.Context, client *http.Client, endpoint string) ([]T, error) {
	var all []T
	next := endpoint

	for next != "" {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, next, nil)
		if err != nil {
			return nil, fmt.Errorf("creating request: %w", err)
		}

		resp, err := client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("http request failed: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("unexpected status %d from %s", resp.StatusCode, next)
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("reading response: %w", err)
		}

		var page struct {
			Next    *string `json:"next"`
			Results []T     `json:"results"`
		}
		if err := json.Unmarshal(body, &page); err != nil {
			return nil, fmt.Errorf("decoding JSON: %w", err)
		}

		all = append(all, page.Results...)
		if page.Next == nil || *page.Next == "" {
			break
		}
		next = *page.Next
	}
	return all, nil
}
