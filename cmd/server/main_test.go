//go:build integration

package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/benhid/swapi-go/internal/client"
	"github.com/benhid/swapi-go/internal/handler"
)

func TestIntegration_ServerLifecycle(t *testing.T) {
	svc, err := client.NewClient("https://swapi.dev/api")
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	h := handler.NewHandler(svc)
	srv := httptest.NewServer(h.Routes())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/people")
	if err != nil {
		t.Fatalf("failed to GET /people: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("expected status 200 OK, got %d\nbody: %s", resp.StatusCode, string(body))
	}

	// The cache is not populated (`srv.FetchAll()` has not been called),
	// but the endpoint should still respond.
	body, _ := io.ReadAll(resp.Body)
	if len(body) == 0 {
		t.Errorf("expected non-empty response body from /people")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	srv.Config.Shutdown(ctx)
}
