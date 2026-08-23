package httpapi

import (
	"context"
	"encoding/json"
	"example.com/signalarchive/internal/clock"
	"example.com/signalarchive/internal/config"
	"example.com/signalarchive/internal/service"
	"example.com/signalarchive/internal/store"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCanceledCreateDoesNotPersistRecord(t *testing.T) {
	repo := store.NewMemory()
	services := service.NewSet(repo, clock.Fixed{Value: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)})
	server := &Server{services: services, settings: config.Default()}
	h := New(services, config.Default())
	req := httptest.NewRequest(http.MethodPost, "/v1/records", strings.NewReader(`{"id":"cancelled-1","title":"Cancelled","summary":"should not persist","source":"runtime","place":"lab","observed_at":"2026-08-01T00:00:00Z","tags":["test"]}`))
	req = req.WithContext(canceledCtx{})
	req.Header.Set("content-type", "application/json")
	res := httptest.NewRecorder()
	server.createRecord(res, req)
	if res.Code == http.StatusCreated {
		t.Fatalf("canceled request must not be reported as created: %s", res.Body.String())
	}
	follow := httptest.NewRequest(http.MethodGet, "/v1/records?source=runtime", nil)
	out := httptest.NewRecorder()
	h.ServeHTTP(out, follow)
	if out.Code != http.StatusOK {
		t.Fatalf("follow-up list status %d body %s", out.Code, out.Body.String())
	}
	var payload struct {
		Records []any `json:"records"`
	}
	if err := json.Unmarshal(out.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Records) != 0 {
		t.Fatalf("canceled record persisted: %s", out.Body.String())
	}
}

type canceledCtx struct{}

func (canceledCtx) Deadline() (time.Time, bool) { return time.Time{}, false }
func (canceledCtx) Done() <-chan struct{} {
	ch := make(chan struct{})
	close(ch)
	return ch
}
func (canceledCtx) Err() error    { return context.Canceled }
func (canceledCtx) Value(any) any { return nil }

func TestCanceledCreateNormalRequestStillWorks(t *testing.T) {
	repo := store.NewMemory()
	now := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	server := &Server{services: service.NewSet(repo, clock.Fixed{Value: now}), settings: config.Default()}
	req := httptest.NewRequest(http.MethodPost, "/v1/records", strings.NewReader(`{"id":"normal-1","title":"Normal","summary":"works","source":"runtime","place":"lab","observed_at":"2026-08-01T00:00:00Z","tags":["test"]}`))
	res := httptest.NewRecorder()
	server.createRecord(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("normal create status %d body %s", res.Code, res.Body.String())
	}
}
