package service

import (
	"context"
	"example.com/signalarchive/internal/clock"
	"example.com/signalarchive/internal/domain"
	"example.com/signalarchive/internal/store"
	"testing"
	"time"
)

func TestCreateAndReview(t *testing.T) {
	m := store.NewMemory()
	s := NewSet(m, clock.Fixed{Value: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)})
	r, err := s.Ingest.Create(context.Background(), domain.SignalRecord{ID: "r1", Title: "T", Summary: "S", Source: "src", Place: "p", ObservedAt: time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC), Tags: []string{"b", "a"}})
	if err != nil || r.State != domain.StatePending {
		t.Fatal(r, err)
	}
	updated, err := s.Review.Apply(context.Background(), "r1", domain.ReviewCase{Decision: domain.DecisionApprove, Reviewer: "u", Note: "ok"})
	if err != nil || updated.State != domain.StateApproved {
		t.Fatal(updated, err)
	}
}
