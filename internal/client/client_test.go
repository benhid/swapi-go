package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewService_ValidAndInvalidURLs(t *testing.T) {
	svc, err := NewClient("https://swapi.dev/api")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if svc == nil {
		t.Fatal("expected non-nil client")
	}

	if _, err := NewClient("://bad-url"); err == nil {
		t.Fatal("expected error for invalid URL, got nil")
	}
}

func TestFetchAll_SinglePage(t *testing.T) {
	type dummy struct {
		Name string `json:"name"`
	}

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"next":    nil,
			"results": []dummy{{Name: "Luke Skywalker"}},
		})
	})
	server := httptest.NewServer(handler)
	defer server.Close()

	ctx := context.Background()
	items, err := fetchAll[dummy](ctx, http.DefaultClient, server.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 1 || items[0].Name != "Luke Skywalker" {
		t.Fatalf("unexpected items: %+v", items)
	}
}

func TestFetchAll_WithPagination(t *testing.T) {
	type dummy struct {
		Name string `json:"name"`
	}
	page1 := map[string]interface{}{
		"next":    "", // will be filled dynamically
		"results": []dummy{{Name: "A"}},
	}
	page2 := map[string]interface{}{
		"next":    nil,
		"results": []dummy{{Name: "B"}},
	}

	var server *httptest.Server
	handler := func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/page2":
			_ = json.NewEncoder(w).Encode(page2)
		default:
			// Set next to full URL
			page1["next"] = server.URL + "/page2"
			_ = json.NewEncoder(w).Encode(page1)
		}
	}
	server = httptest.NewServer(http.HandlerFunc(handler))
	defer server.Close()

	ctx := context.Background()
	items, err := fetchAll[dummy](ctx, http.DefaultClient, server.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []string{"A", "B"}
	if len(items) != len(want) {
		t.Fatalf("expected %d items, got %d", len(want), len(items))
	}
	for i, v := range want {
		if items[i].Name != v {
			t.Errorf("expected %s, got %s", v, items[i].Name)
		}
	}
}
