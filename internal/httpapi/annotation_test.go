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
	"strings"
	"testing"
	"time"
)

func TestCanceledReviewDoesNotChangeState(t *testing.T) {
	repo := store.NewMemory()
	now := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	if err := repo.Put(context.Background(), domain.SignalRecord{ID: "review-cancel-1", Title: "T", Summary: "S", Source: "src", Place: "lab", ObservedAt: now, Tags: []string{"x"}, State: domain.StatePending}); err != nil {
		t.Fatal(err)
	}
	services := service.NewSet(repo, clock.Fixed{Value: now})
	server := &Server{services: services, settings: config.Default()}
	req := httptest.NewRequest(http.MethodPost, "/v1/records/review-cancel-1/review", strings.NewReader(`{"decision":"approve","reviewer":"r","note":"n"}`)).WithContext(canceledCtx{})
	req.Header.Set("content-type", "application/json")
	res := httptest.NewRecorder()
	server.review(res, req)
	if res.Code == http.StatusOK {
		t.Fatalf("canceled review must not succeed: %s", res.Body.String())
	}
	record, err := repo.Get(context.Background(), "review-cancel-1")
	if err != nil {
		t.Fatal(err)
	}
	if record.State != domain.StatePending {
		t.Fatalf("canceled review changed state to %s", record.State)
	}
}

type canceledCtx struct{}

func (canceledCtx) Deadline() (time.Time, bool) { return time.Time{}, false }
func (canceledCtx) Done() <-chan struct{}       { ch := make(chan struct{}); close(ch); return ch }
func (canceledCtx) Err() error                  { return context.Canceled }
func (canceledCtx) Value(any) any               { return nil }

func TestCanceledReviewNormalRequestStillWorks(t *testing.T) {
	repo := store.NewMemory()
	now := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	if err := repo.Put(context.Background(), domain.SignalRecord{ID: "review-normal-1", Title: "T", Summary: "S", Source: "src", Place: "lab", ObservedAt: now, Tags: []string{"x"}, State: domain.StatePending}); err != nil {
		t.Fatal(err)
	}
	server := &Server{services: service.NewSet(repo, clock.Fixed{Value: now}), settings: config.Default()}
	req := httptest.NewRequest(http.MethodPost, "/v1/records/review-normal-1/review", strings.NewReader(`{"decision":"approve","reviewer":"r","note":"n"}`))
	res := httptest.NewRecorder()
	server.review(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("normal review status %d body %s", res.Code, res.Body.String())
	}
}
