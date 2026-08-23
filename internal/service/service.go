package service

import (
	"context"
	"strings"
	"time"

	"example.com/signalarchive/internal/clock"
	"example.com/signalarchive/internal/domain"
	"example.com/signalarchive/internal/insight"
	"example.com/signalarchive/internal/limits"
	"example.com/signalarchive/internal/policy"
	"example.com/signalarchive/internal/store"
	"example.com/signalarchive/internal/validate"
)

type Set struct {
	Ingest   *RecordService
	Search   *SearchService
	Review   *ReviewService
	Export   *ExportService
	Metrics  *Metrics
	Insights *insight.Engine
	Rules    policy.Rules
	Guard    limits.Guard
}

func NewSet(repo store.Repository, c clock.Clock) *Set {
	records := NewRecordService(repo, c)
	return &Set{Ingest: records, Search: NewSearchService(repo), Review: NewReviewService(repo, c), Export: NewExportService(repo, c), Metrics: NewMetrics(repo), Insights: insight.New(repo, c.Now), Rules: policy.DefaultRules(), Guard: limits.Default()}
}

type RecordService struct {
	repo  store.Repository
	clock clock.Clock
	rules policy.Rules
}

func NewRecordService(repo store.Repository, c clock.Clock) *RecordService {
	return &RecordService{repo: repo, clock: c, rules: policy.DefaultRules()}
}

func (s *RecordService) Create(ctx context.Context, r domain.SignalRecord) (domain.SignalRecord, error) {
	r = s.rules.NormalizeRecord(r)
	if err := s.rules.Validate(r, s.clock.Now()); err != nil {
		return domain.SignalRecord{}, err
	}
	r.Title = trim(r.Title)
	r.Summary = trim(r.Summary)
	r.Source = trim(r.Source)
	r.Place = trim(r.Place)
	if err := validateRecord(r); err != nil {
		return domain.SignalRecord{}, err
	}
	if r.ID == "" {
		r.ID = makeID(r.Source, s.clock.Now())
	}
	if err := ctx.Err(); err != nil {
		return domain.SignalRecord{}, err
	}
	now := s.clock.Now()
	r.State = domain.StatePending
	r.CreatedAt = now
	r.UpdatedAt = now
	r.Tags = deduplicateLabels(r.Tags)
	txn := store.Begin(s.repo)
	txn.Add(r)
	if err := txn.Commit(ctx); err != nil {
		txn.Rollback()
		return domain.SignalRecord{}, err
	}
	return r, nil
}

func validateRecord(r domain.SignalRecord) error {
	return validate.RecordInput(r.Title, r.Summary, r.Source, r.Place, r.Tags)
}

func trim(value string) string { return strings.TrimSpace(value) }
func makeID(source string, now time.Time) string {
	return source + "-" + now.Format("20060102150405.000000000")
}
