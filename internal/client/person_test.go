package client

import (
	"reflect"
	"testing"
	"time"
)

func TestPeople_SortAndPaginate(t *testing.T) {
	people := []Person{
		{Name: "Luke", Created: time.Now().Add(-2 * time.Hour)},
		{Name: "Leia", Created: time.Now().Add(-1 * time.Hour)},
		{Name: "Han", Created: time.Now().Add(-3 * time.Hour)},
	}

	tests := []struct {
		name      string
		q         QueryOptions
		wantNames []string
		wantTotal int
	}{
		{
			name:      "filter by name substring",
			q:         QueryOptions{Search: "le"},
			wantNames: []string{"Leia"},
			wantTotal: 1,
		},
		{
			name:      "paginate page 2 limit 2",
			q:         QueryOptions{Page: 2, Limit: 2, SortBy: "name", Order: "asc"},
			wantNames: []string{"Luke"},
			wantTotal: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			list, total := sortAndPaginatePeople(people, tt.q)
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
