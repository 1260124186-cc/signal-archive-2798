package httpapi

import (
	"example.com/signalarchive/internal/clock"
	"example.com/signalarchive/internal/config"
	"example.com/signalarchive/internal/service"
	"example.com/signalarchive/internal/store"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCreateEndpoint(t *testing.T) {
	s := service.NewSet(store.NewMemory(), clock.Fixed{Value: time.Now()})
	h := New(s, config.Default())
	req := httptest.NewRequest("POST", "/v1/records", strings.NewReader(`{"id":"x","title":"T","summary":"S","source":"src","place":"p","observed_at":"2026-01-02T03:04:05Z","tags":["a"]}`))
	req.Header.Set("content-type", "application/json")
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != 201 {
		t.Fatalf("status %d body %s", res.Code, res.Body.String())
	}
}
