package client

import (
	"testing"
	"time"
)

type mockSortable struct {
	name    string
	created time.Time
}

func (m mockSortable) GetName() string       { return m.name }
func (m mockSortable) GetCreated() time.Time { return m.created }

func TestSortByName_Less(t *testing.T) {
	a := mockSortable{name: "Alice"}
	b := mockSortable{name: "bob"}

	sorter := SortByName{}

	if !sorter.Less(a, b) {
		t.Errorf("expected Alice < bob (case insensitive)")
	}

	if sorter.Less(b, a) {
		t.Errorf("expected bob !< Alice (case insensitive)")
	}

	c := mockSortable{name: "Bob"}
	if sorter.Less(b, c) {
		t.Errorf("expected bob == Bob → false")
	}
}

func TestSortByCreated_Less(t *testing.T) {
	now := time.Now()
	a := mockSortable{created: now.Add(-time.Hour)}
	b := mockSortable{created: now}

	sorter := SortByCreated{}

	if !sorter.Less(a, b) {
		t.Errorf("expected older time (%v) < newer time (%v)", a.created, b.created)
	}

	if sorter.Less(b, a) {
		t.Errorf("expected newer time (%v) !< older time (%v)", b.created, a.created)
	}

	c := mockSortable{created: b.created}
	if sorter.Less(b, c) {
		t.Errorf("expected same time (%v) → false", b.created)
	}
}
