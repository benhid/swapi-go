package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/benhid/swapi-go/internal/client"
)

// mockService implements client.SwapiClient for testing.
type mockService struct {
	ListPeopleFunc  func() ([]client.Person, int, error)
	ListPlanetsFunc func() ([]client.Planet, int, error)
}

func (m *mockService) ListPeople(client.QueryOptions) ([]client.Person, int, error) {
	return m.ListPeopleFunc()
}

func (m *mockService) ListPlanets(client.QueryOptions) ([]client.Planet, int, error) {
	return m.ListPlanetsFunc()
}

func (m *mockService) GetLastUpdate() time.Time {
	return time.Time{}
}

func TestListPeople_NoData(t *testing.T) {
	mockSvc := &mockService{
		ListPeopleFunc: func() ([]client.Person, int, error) {
			return []client.Person{}, 0, nil // empty list
		},
	}
	h := NewHandler(mockSvc)

	req := httptest.NewRequest(http.MethodGet, "/people", nil)
	rec := httptest.NewRecorder()

	h.ListPeople(rec, req)

	resp := rec.Result()
	defer resp.Body.Close()

	if got, want := resp.StatusCode, http.StatusOK; got != want {
		t.Fatalf("unexpected status code: got %d, want %d", got, want)
	}

	var body map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode JSON response: %v", err)
	}

	if _, ok := body["data"]; !ok {
		t.Errorf("expected key 'results' in response body")
	}

	if results, ok := body["data"].([]interface{}); ok && len(results) != 0 {
		t.Errorf("expected no data, got %d", len(results))
	}
}
