package httpapi

import (
	"context"
	"encoding/json"
	"example.com/signalarchive/internal/clock"
	"example.com/signalarchive/internal/config"
	"example.com/signalarchive/internal/domain"
	"example.com/signalarchive/internal/service"
	"example.com/signalarchive/internal/store"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestExportOmitsPendingRecords(t *testing.T) {
	repo := store.NewMemory()
	now := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	for _, record := range []domain.SignalRecord{
		{ID: "pending-1", Title: "Pending", Summary: "not ready", Source: "src", Place: "lab", ObservedAt: now, Tags: []string{"x"}, State: domain.StatePending},
		{ID: "approved-1", Title: "Approved", Summary: "ready", Source: "src", Place: "lab", ObservedAt: now, Tags: []string{"x"}, State: domain.StateApproved},
	} {
		if err := repo.Put(context.Background(), record); err != nil {
			t.Fatal(err)
		}
	}
	h := New(service.NewSet(repo, clock.Fixed{Value: now}), config.Default())
	for _, path := range []string{"/v1/archive/export", "/v1/archive/export?format=jsonl"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		res := httptest.NewRecorder()
		h.ServeHTTP(res, req)
		if res.Code != http.StatusOK {
			t.Fatalf("%s status %d body %s", path, res.Code, res.Body.String())
		}
		if strings.Contains(res.Body.String(), "pending-1") {
			t.Fatalf("pending record leaked into export: %s", res.Body.String())
		}
		var row map[string]any
		if err := json.Unmarshal([]byte(strings.TrimSpace(res.Body.String())), &row); err != nil {
			t.Fatalf("invalid export body: %v", err)
		}
		if row["id"] != "approved-1" {
			t.Fatalf("unexpected exported record: %v", row["id"])
		}
	}
}

func TestExportIncludesApprovedRecords(t *testing.T) {
	repo := store.NewMemory()
	now := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	if err := repo.Put(context.Background(), domain.SignalRecord{ID: "approved-only", Title: "A", Summary: "S", Source: "src", Place: "lab", ObservedAt: now, Tags: []string{"x"}, State: domain.StateApproved}); err != nil {
		t.Fatal(err)
	}
	h := New(service.NewSet(repo, clock.Fixed{Value: now}), config.Default())
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/v1/archive/export", nil))
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), "approved-only") {
		t.Fatalf("approved export missing: %d %s", res.Code, res.Body.String())
	}
}
