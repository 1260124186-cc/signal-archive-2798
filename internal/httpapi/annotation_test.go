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
	"sync"
	"testing"
	"time"
)

func TestExportUsesOneConsistentSnapshot(t *testing.T) {
	now := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	repo := &switchingRepo{base: store.NewMemory(), now: now}
	if err := repo.base.Put(context.Background(), domain.SignalRecord{ID: "approved-1", Title: "A", Summary: "S", Source: "src", Place: "lab", ObservedAt: now, Tags: []string{"x"}, State: domain.StateApproved}); err != nil {
		t.Fatal(err)
	}
	h := New(service.NewSet(repo, clock.Fixed{Value: now}), config.Default())
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/v1/archive/export", nil))
	if res.Code != http.StatusOK {
		t.Fatalf("status %d body %s", res.Code, res.Body.String())
	}
	if res.Header().Get("x-record-count") != "1" {
		t.Fatalf("count header=%q body=%s", res.Header().Get("x-record-count"), res.Body.String())
	}
	lines := splitNonEmpty(res.Body.String())
	if len(lines) != 1 {
		t.Fatalf("snapshot changed between header and body: %d lines in %s", len(lines), res.Body.String())
	}
	var row map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &row); err != nil {
		t.Fatal(err)
	}
	if row["id"] != "approved-1" {
		t.Fatalf("unexpected row %v", row["id"])
	}
}

func splitNonEmpty(s string) []string {
	var out []string
	for _, line := range strings.Split(s, "\n") {
		if strings.TrimSpace(line) != "" {
			out = append(out, line)
		}
	}
	return out
}

type switchingRepo struct {
	base      *store.Memory
	now       time.Time
	mu        sync.Mutex
	snapshots int
}

func (r *switchingRepo) Put(ctx context.Context, record domain.SignalRecord) error {
	return r.base.Put(ctx, record)
}
func (r *switchingRepo) Get(ctx context.Context, id string) (domain.SignalRecord, error) {
	return r.base.Get(ctx, id)
}
func (r *switchingRepo) Replace(ctx context.Context, record domain.SignalRecord) error {
	return r.base.Replace(ctx, record)
}
func (r *switchingRepo) List(ctx context.Context, q domain.SearchQuery) ([]domain.SignalRecord, error) {
	return r.base.List(ctx, q)
}
func (r *switchingRepo) Snapshot(ctx context.Context, q domain.SearchQuery) ([]domain.SignalRecord, error) {
	r.mu.Lock()
	r.snapshots++
	n := r.snapshots
	r.mu.Unlock()
	if n == 3 {
		_ = r.base.Put(context.Background(), domain.SignalRecord{ID: "approved-2", Title: "B", Summary: "S", Source: "src", Place: "lab", ObservedAt: r.now, Tags: []string{"x"}, State: domain.StateApproved})
	}
	return r.base.Snapshot(ctx, q)
}

func TestExportSnapshotStableWithoutMutation(t *testing.T) {
	now := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	repo := &staticRepo{base: store.NewMemory()}
	if err := repo.base.Put(context.Background(), domain.SignalRecord{ID: "stable-1", Title: "A", Summary: "S", Source: "src", Place: "lab", ObservedAt: now, Tags: []string{"x"}, State: domain.StateApproved}); err != nil {
		t.Fatal(err)
	}
	h := New(service.NewSet(repo, clock.Fixed{Value: now}), config.Default())
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/v1/archive/export", nil))
	if res.Code != http.StatusOK || res.Header().Get("x-record-count") != "1" || len(splitNonEmpty(res.Body.String())) != 1 {
		t.Fatalf("stable export changed: %d %q %s", res.Code, res.Header().Get("x-record-count"), res.Body.String())
	}
}

type staticRepo struct{ base *store.Memory }

func (r *staticRepo) Put(c context.Context, x domain.SignalRecord) error { return r.base.Put(c, x) }
func (r *staticRepo) Get(c context.Context, id string) (domain.SignalRecord, error) {
	return r.base.Get(c, id)
}
func (r *staticRepo) Replace(c context.Context, x domain.SignalRecord) error {
	return r.base.Replace(c, x)
}
func (r *staticRepo) List(c context.Context, q domain.SearchQuery) ([]domain.SignalRecord, error) {
	return r.base.List(c, q)
}
func (r *staticRepo) Snapshot(c context.Context, q domain.SearchQuery) ([]domain.SignalRecord, error) {
	return r.base.Snapshot(c, q)
}
