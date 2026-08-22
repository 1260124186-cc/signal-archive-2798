package httpapi

import (
  "context"
  "net/http"
  "net/http/httptest"
  "sync"
  "testing"
  "time"
  "example.com/signalarchive/internal/clock"
  "example.com/signalarchive/internal/config"
  "example.com/signalarchive/internal/domain"
  "example.com/signalarchive/internal/service"
  "example.com/signalarchive/internal/store"
)

type blockingRepo struct { mu sync.Mutex; calls int; started chan struct{} }
func (r *blockingRepo) Put(context.Context, domain.SignalRecord) error{return nil}
func (r *blockingRepo) Get(context.Context,string)(domain.SignalRecord,error){return domain.SignalRecord{},domain.ErrNotFound}
func (r *blockingRepo) Replace(context.Context,domain.SignalRecord)error{return nil}
func (r *blockingRepo) List(context.Context,domain.SearchQuery)([]domain.SignalRecord,error){return nil,nil}
func (r *blockingRepo) Snapshot(ctx context.Context,_ domain.SearchQuery)([]domain.SignalRecord,error){
 r.mu.Lock(); r.calls++; n:=r.calls; r.mu.Unlock()
 if n==1 { close(r.started); <-ctx.Done(); return nil,ctx.Err() }
 return []domain.SignalRecord{{ID:"ok",State:domain.StateApproved}},nil
}
func testExportHandler(repo store.Repository) http.Handler { c:=config.Default(); c.WriteTimeout=100*time.Millisecond; return New(service.NewSet(repo,clock.Fixed{Value:time.Date(2026,1,2,3,4,5,0,time.UTC)}),c) }
func doExport(h http.Handler, ctx context.Context) *httptest.ResponseRecorder { req:=httptest.NewRequestWithContext(ctx,http.MethodGet,"/v1/archive/export",nil); rec:=httptest.NewRecorder(); h.ServeHTTP(rec,req); return rec }
func TestCanceledExportReleasesCapacity(t *testing.T) {
 repo:=&blockingRepo{started:make(chan struct{})}; h:=testExportHandler(repo)
 ctx,cancel:=context.WithCancel(context.Background()); done:=make(chan struct{}); go func(){ doExport(h,ctx); close(done) }()
 <-repo.started; cancel(); <-done
 rec:=doExport(h,context.Background())
 if rec.Code!=http.StatusOK { t.Fatalf("second export blocked after canceled first request: status=%d body=%s",rec.Code,rec.Body.String()) }
}
func TestSuccessfulExportsRemainAvailable(t *testing.T) {
 repo:=&blockingRepo{started:make(chan struct{})}; h:=testExportHandler(repo)
 ctx,cancel:=context.WithCancel(context.Background()); go func(){ doExport(h,ctx) }(); <-repo.started; cancel(); time.Sleep(5*time.Millisecond)
 // A fresh handler/repository must still serve an ordinary successful export.
 h=testExportHandler(&staticRepo{}); rec:=doExport(h,context.Background()); if rec.Code!=http.StatusOK {t.Fatalf("normal export status=%d",rec.Code)}
}
type staticRepo struct{}
func (*staticRepo) Put(context.Context,domain.SignalRecord)error{return nil}
func (*staticRepo) Get(context.Context,string)(domain.SignalRecord,error){return domain.SignalRecord{},domain.ErrNotFound}
func (*staticRepo) Replace(context.Context,domain.SignalRecord)error{return nil}
func (*staticRepo) List(context.Context,domain.SearchQuery)([]domain.SignalRecord,error){return nil,nil}
func (*staticRepo) Snapshot(context.Context,domain.SearchQuery)([]domain.SignalRecord,error){return []domain.SignalRecord{{ID:"ok",State:domain.StateApproved}},nil}
