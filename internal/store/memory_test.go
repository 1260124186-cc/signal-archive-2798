package store

import (
	"context"
	"example.com/signalarchive/internal/domain"
	"testing"
	"time"
)

func TestMemoryPutList(t *testing.T) {
	m := NewMemory()
	r := domain.SignalRecord{ID: "one", Source: "s", Place: "p", ObservedAt: time.Now(), Tags: []string{"x"}, State: domain.StatePending}
	if err := m.Put(context.Background(), r); err != nil {
		t.Fatal(err)
	}
	rows, err := m.List(context.Background(), domain.SearchQuery{Source: "s"})
	if err != nil || len(rows) != 1 {
		t.Fatalf("rows=%v err=%v", rows, err)
	}
}
