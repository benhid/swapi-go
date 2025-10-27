package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/benhid/swapi-go/internal/client"
	"github.com/gorilla/mux"
)

// Handler holds a reference to the client layer.
type Handler struct {
	svc client.SwapiClient
}

// NewHandler creates a new Handler instance.
func NewHandler(svc client.SwapiClient) *Handler {
	return &Handler{svc: svc}
}

// Routes registers all HTTP routes handled by this client.
func (h *Handler) Routes() http.Handler {
	r := mux.NewRouter()
	// logging middleware
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			next.ServeHTTP(w, r)
			log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
		})
	})
	r.HandleFunc("/people", h.ListPeople).Methods(http.MethodGet)
	r.HandleFunc("/planets", h.ListPlanets).Methods(http.MethodGet)
	r.HandleFunc("/health", h.Health).Methods(http.MethodGet)
	return r
}

// parseQuery extracts pagination, sorting, and filtering options from the request URL.
func parseQuery(r *http.Request) client.QueryOptions {
	q := r.URL.Query()

	// Helper to safely parse int with fallback
	parseInt := func(key string, def int) int {
		v, err := strconv.Atoi(q.Get(key))
		if err != nil || v <= 0 {
			return def
		}
		return v
	}

	page := parseInt("page", 1)
	limit := parseInt("limit", 15)

	order := q.Get("order")
	if order != "desc" {
		order = "asc"
	}

	return client.QueryOptions{
		Page:   page,
		Limit:  limit,
		Search: q.Get("search"),
		SortBy: q.Get("sort"),
		Order:  order,
	}
}

// writeJSON serializes data to JSON and writes it to the response writer.
// It automatically sets appropriate headers and handles encoding errors.
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("failed to encode JSON response: %v", err)
	}
}

// ListPeople handles GET /people and returns a paginated list of characters.
func (h *Handler) ListPeople(w http.ResponseWriter, r *http.Request) {
	q := parseQuery(r)
	items, total, err := h.svc.ListPeople(q)
	if err != nil {
		log.Printf("error listing people: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"page":  q.Page,
		"limit": q.Limit,
		"total": total,
		"data":  items,
	})
}

// ListPlanets handles GET /planets and returns a paginated list of planets.
func (h *Handler) ListPlanets(w http.ResponseWriter, r *http.Request) {
	q := parseQuery(r)
	items, total, err := h.svc.ListPlanets(q)
	if err != nil {
		log.Printf("error listing planets: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"page":  q.Page,
		"limit": q.Limit,
		"total": total,
		"data":  items,
	})
}

// Health provides a basic health check endpoint.
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	// For now, no external calls — but context used for future checks
	_ = ctx

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"ok":          true,
		"last_update": h.svc.GetLastUpdate().Format(time.RFC3339),
		"timestamp":   time.Now().Format(time.RFC3339),
	})
}
