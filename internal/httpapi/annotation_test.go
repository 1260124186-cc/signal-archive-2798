package httpapi

import (
        "context"
    "encoding/json"
    "io"
    "strconv"
    "net/http"
    "net/http/httptest"
    "strings"
    "sync"
    "testing"
    "time"

    "example.com/signalarchive/internal/clock"
    "example.com/signalarchive/internal/config"
    "example.com/signalarchive/internal/domain"
    "example.com/signalarchive/internal/service"
    "example.com/signalarchive/internal/store"
)

func testHandler(t *testing.T) http.Handler {
    return New(service.NewSet(store.NewMemory(), clock.Fixed{Value: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}), config.Default())
}
func testCreate(t *testing.T, h http.Handler, id, source string) {
    t.Helper()
    body := `{"id":"`+id+`","title":"Field note","summary":"Observed signal","source":"`+source+`","place":"ridge","observed_at":"2026-01-02T03:04:05Z","tags":["bird"]}`
    req := httptest.NewRequest(http.MethodPost, "/v1/records", strings.NewReader(body))
    req.Header.Set("content-type", "application/json")
    rec := httptest.NewRecorder(); h.ServeHTTP(rec, req)
    if rec.Code != http.StatusCreated { t.Fatalf("create %s: status=%d body=%s", id, rec.Code, rec.Body.String()) }
}
func testReview(t *testing.T, h http.Handler, id, decision string) *httptest.ResponseRecorder {
    t.Helper()
    req := httptest.NewRequest(http.MethodPost, "/v1/records/"+id+"/review", strings.NewReader(`{"decision":"`+decision+`","reviewer":"r1","note":"checked"}`))
    req.Header.Set("content-type", "application/json")
    rec := httptest.NewRecorder(); h.ServeHTTP(rec, req); return rec
}
func responseRecord(t *testing.T, rec *httptest.ResponseRecorder) domain.SignalRecord {
    t.Helper(); var payload struct{ Record domain.SignalRecord }
    if err:=json.Unmarshal(rec.Body.Bytes(), &payload); err!=nil { t.Fatal(err) }
    return payload.Record
}

func TestConcurrentArchiveRequests(t *testing.T) {
    h:=testHandler(t); testCreate(t,h,"race-1","field")
    if rec:=testReview(t,h,"race-1","approve"); rec.Code != http.StatusOK { t.Fatalf("approve: %d %s",rec.Code,rec.Body.String()) }
    var wg sync.WaitGroup
    for i:=0;i<24;i++ { wg.Add(1); go func(){ defer wg.Done(); req:=httptest.NewRequest(http.MethodGet,"/v1/archive/export",nil); rec:=httptest.NewRecorder(); h.ServeHTTP(rec,req) }() }
    wg.Wait()
}
func TestConcurrentIngestAndExport(t *testing.T) {
    h:=testHandler(t); var wg sync.WaitGroup
    for i:=0;i<16;i++ { wg.Add(1); go func(i int){ defer wg.Done(); testCreate(t,h,fmtID(i),"field") }(i) }
    for i:=0;i<16;i++ { wg.Add(1); go func(){ defer wg.Done(); req:=httptest.NewRequest(http.MethodGet,"/v1/archive/export",nil); rec:=httptest.NewRecorder(); h.ServeHTTP(rec,req) }() }
    wg.Wait()
}
func fmtID(i int) string { return "concurrent-"+strconv.Itoa(i) }

func TestExportHonorsCanceledRequest(t *testing.T) {
	repo := &cancelRepo{}
	s := service.NewSet(repo, clock.Fixed{Value: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.Export.Bundle(ctx, domain.SearchQuery{}); err == nil {
		t.Fatal("canceled export returned success")
	}
}
type cancelRepo struct{}
func (r *cancelRepo) Put(context.Context, domain.SignalRecord) error{return nil}
func (r *cancelRepo) Get(context.Context,string)(domain.SignalRecord,error){return domain.SignalRecord{},domain.ErrNotFound}
func (r *cancelRepo) Replace(context.Context,domain.SignalRecord)error{return nil}
func (r *cancelRepo) List(context.Context,domain.SearchQuery)([]domain.SignalRecord,error){return nil,nil}
func (r *cancelRepo) Snapshot(ctx context.Context,_ domain.SearchQuery)([]domain.SignalRecord,error){
    select { case <-ctx.Done(): return nil,ctx.Err(); case <-time.After(80*time.Millisecond): return []domain.SignalRecord{{ID:"x",State:domain.StateApproved}},nil }
}

func TestMissingReviewPreservesNotFound(t *testing.T) {
    h:=testHandler(t); rec:=testReview(t,h,"missing","return")
    if rec.Code != http.StatusNotFound { t.Fatalf("missing review status=%d body=%s",rec.Code,rec.Body.String()) }
}
func TestDuplicateRecordPreservesConflict(t *testing.T) {
    h:=testHandler(t); testCreate(t,h,"dup-1","field")
    rec:=httptest.NewRecorder(); req:=httptest.NewRequest(http.MethodPost,"/v1/records",strings.NewReader(`{"id":"dup-1","title":"Field note","summary":"Observed signal","source":"field","place":"ridge","observed_at":"2026-01-02T03:04:05Z","tags":["bird"]}`)); req.Header.Set("content-type","application/json"); h.ServeHTTP(rec,req)
    if rec.Code != http.StatusConflict { t.Fatalf("duplicate status=%d body=%s",rec.Code,rec.Body.String()) }
}

func TestApprovedRecordCannotRegress(t *testing.T) {
    h:=testHandler(t); testCreate(t,h,"state-1","field")
    if rec:=testReview(t,h,"state-1","approve"); rec.Code != http.StatusOK { t.Fatal(rec.Code) }
    rec:=testReview(t,h,"state-1","return")
    if rec.Code != http.StatusConflict { t.Fatalf("approved record regressed: status=%d body=%s",rec.Code,rec.Body.String()) }
}
func TestReturnedDecisionKeepsReturnedState(t *testing.T) {
    h:=testHandler(t); testCreate(t,h,"state-2","field")
    rec:=testReview(t,h,"state-2","return")
    if rec.Code != http.StatusOK { t.Fatalf("return status=%d body=%s",rec.Code,rec.Body.String()) }
    if got:=responseRecord(t,rec).State; got != domain.StateReturned { t.Fatalf("state=%s",got) }
}

func TestSearchFilterCanSwitchAcrossRequests(t *testing.T) {
	h := testHandler(t)
	testCreate(t, h, "switch-1", "alpha")
	testCreate(t, h, "switch-2", "beta")
	for _, source := range []string{"alpha", "beta"} {
		req := httptest.NewRequest(http.MethodGet, "/v1/records?source="+source, nil)
		rec := httptest.NewRecorder(); h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK { t.Fatalf("source=%s status=%d", source, rec.Code) }
		var payload struct{ Total int }
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil { t.Fatal(err) }
		if payload.Total != 1 { t.Fatalf("source=%s total=%d", source, payload.Total) }
	}
}

func TestSearchFilterDoesNotLeakAcrossRequests(t *testing.T) {
    h:=testHandler(t); testCreate(t,h,"search-1","alpha"); testCreate(t,h,"search-2","beta")
    req:=httptest.NewRequest(http.MethodGet,"/v1/records?source=alpha",nil); rec:=httptest.NewRecorder(); h.ServeHTTP(rec,req)
    if rec.Code != http.StatusOK { t.Fatal(rec.Code) }
    req=httptest.NewRequest(http.MethodGet,"/v1/records",nil); rec=httptest.NewRecorder(); h.ServeHTTP(rec,req)
    if rec.Code != http.StatusOK { t.Fatal(rec.Code) }
    var payload struct{ Total int; Records []domain.SignalRecord }
    raw,_:=io.ReadAll(rec.Body); if err:=json.Unmarshal(raw,&payload); err!=nil {t.Fatal(err)}
    if payload.Total != 2 { t.Fatalf("unfiltered search leaked previous source: total=%d body=%s",payload.Total,raw) }
}

