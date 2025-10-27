package client

import (
	"reflect"
	"testing"
	"time"
)

func TestPlanet_SortAndPaginate(t *testing.T) {
	planets := []Planet{
		{Name: "Yavin IV", Created: time.Now().Add(-2 * time.Hour)},
		{Name: "Alderaan", Created: time.Now().Add(-1 * time.Hour)},
		{Name: "Coruscant", Created: time.Now().Add(-3 * time.Hour)},
	}

	tests := []struct {
		name      string
		q         QueryOptions
		wantNames []string
		wantTotal int
	}{
		{
			name:      "filter by name substring",
			q:         QueryOptions{Search: "iv"},
			wantNames: []string{"Yavin IV"},
			wantTotal: 1,
		},
		{
			name:      "paginate page 2 limit 2",
			q:         QueryOptions{Page: 2, Limit: 2, SortBy: "name", Order: "asc"},
			wantNames: []string{"Yavin IV"},
			wantTotal: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			list, total := sortAndPaginatePlanets(planets, tt.q)
			if total != tt.wantTotal {
				t.Errorf("expected total %d, got %d", tt.wantTotal, total)
			}
			got := make([]string, len(list))
			for i, p := range list {
				got[i] = p.Name
			}
			if !reflect.DeepEqual(got, tt.wantNames) {
				t.Errorf("expected names %v, got %v", tt.wantNames, got)
			}
		})
	}
}
