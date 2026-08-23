package httpapi

import (
	"context"
	"example.com/signalarchive/internal/clock"
	"example.com/signalarchive/internal/config"
	"example.com/signalarchive/internal/domain"
	"example.com/signalarchive/internal/service"
	"example.com/signalarchive/internal/store"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHealthStopsWorkWhenRequestIsCanceled(t *testing.T) {
	repo := &blockingRepo{row: domain.SignalRecord{ID: "health-1", State: domain.StateApproved}}
	services := service.NewSet(repo, clock.Fixed{Value: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)})
	server := &Server{services: services, settings: config.Default()}
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil).WithContext(contextCanceled{})
	res := httptest.NewRecorder()
	done := make(chan struct{})
	go func() { server.health(res, req); close(done) }()
	select {
	case <-done:
	case <-time.After(150 * time.Millisecond):
		t.Fatal("health continued repository work after request cancellation")
	}
	if res.Code != http.StatusOK {
		t.Fatalf("status %d body %s", res.Code, res.Body.String())
	}
}

type contextCanceled struct{}

func (contextCanceled) Deadline() (time.Time, bool) { return time.Time{}, false }
func (contextCanceled) Done() <-chan struct{}       { ch := make(chan struct{}); close(ch); return ch }
func (contextCanceled) Err() error                  { return context.Canceled }
func (contextCanceled) Value(any) any               { return nil }

type blockingRepo struct{ row domain.SignalRecord }

func (r *blockingRepo) Put(context.Context, domain.SignalRecord) error           { return nil }
func (r *blockingRepo) Get(context.Context, string) (domain.SignalRecord, error) { return r.row, nil }
func (r *blockingRepo) Replace(context.Context, domain.SignalRecord) error       { return nil }
func (r *blockingRepo) List(ctx context.Context, _ domain.SearchQuery) ([]domain.SignalRecord, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(2 * time.Second):
		return []domain.SignalRecord{r.row}, nil
	}
}
func (r *blockingRepo) Snapshot(ctx context.Context, q domain.SearchQuery) ([]domain.SignalRecord, error) {
	return r.List(ctx, q)
}

var _ store.Repository = (*blockingRepo)(nil)

func TestHealthReturnsHealthyWithResponsiveRepository(t *testing.T) {
	repo := &fastRepo{row: domain.SignalRecord{ID: "fast", State: domain.StateApproved}}
	server := &Server{services: service.NewSet(repo, clock.Fixed{Value: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)}), settings: config.Default()}
	res := httptest.NewRecorder()
	server.health(res, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if res.Code != http.StatusOK {
		t.Fatalf("health status %d body %s", res.Code, res.Body.String())
	}
}

type fastRepo struct{ row domain.SignalRecord }

func (r *fastRepo) Put(context.Context, domain.SignalRecord) error           { return nil }
func (r *fastRepo) Get(context.Context, string) (domain.SignalRecord, error) { return r.row, nil }
func (r *fastRepo) Replace(context.Context, domain.SignalRecord) error       { return nil }
func (r *fastRepo) List(context.Context, domain.SearchQuery) ([]domain.SignalRecord, error) {
	return []domain.SignalRecord{r.row}, nil
}
func (r *fastRepo) Snapshot(c context.Context, q domain.SearchQuery) ([]domain.SignalRecord, error) {
	return r.List(c, q)
}
