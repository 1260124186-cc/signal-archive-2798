package transport

import (
	"example.com/signalarchive/internal/domain"
	"time"
)

type CreateRecordRequest struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	Summary    string    `json:"summary"`
	Source     string    `json:"source"`
	Place      string    `json:"place"`
	ObservedAt time.Time `json:"observed_at"`
	Tags       []string  `json:"tags"`
}

func (r CreateRecordRequest) Domain() domain.SignalRecord {
	return domain.SignalRecord{ID: r.ID, Title: r.Title, Summary: r.Summary, Source: r.Source, Place: r.Place, ObservedAt: r.ObservedAt, Tags: r.Tags}
}

type ReviewRequest struct {
	Decision domain.Decision `json:"decision"`
	Reviewer string          `json:"reviewer"`
	Note     string          `json:"note"`
}

func (r ReviewRequest) Domain(id string) domain.ReviewCase {
	return domain.ReviewCase{RecordID: id, Decision: r.Decision, Reviewer: r.Reviewer, Note: r.Note}
}
