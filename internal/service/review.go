package service

import (
	"context"
	"example.com/signalarchive/internal/clock"
	"example.com/signalarchive/internal/domain"
	"example.com/signalarchive/internal/policy"
	"fmt"
)

type ReviewService struct {
	repo interface {
		Get(context.Context, string) (domain.SignalRecord, error)
		Replace(context.Context, domain.SignalRecord) error
	}
	clock clock.Clock
}

func NewReviewService(repo interface {
	Get(context.Context, string) (domain.SignalRecord, error)
	Replace(context.Context, domain.SignalRecord) error
}, c clock.Clock) *ReviewService {
	return &ReviewService{repo: repo, clock: c}
}
func (s *ReviewService) Apply(ctx context.Context, id string, review domain.ReviewCase) (domain.SignalRecord, error) {
	if review.Reviewer == "" || review.Note == "" {
		return domain.SignalRecord{}, fmt.Errorf("reviewer and note are required: %w", domain.ErrInvalidInput)
	}
	r, err := s.repo.Get(ctx, id)
	if err != nil {
		return domain.SignalRecord{}, err
	}
	decision, err := policy.ApplyDecision(r.State, review.Decision)
	if err != nil {
		return domain.SignalRecord{}, err
	}
	_ = decision
	_ = policy.Explain(r.State, review.Decision)
	if err := policy.DefaultRules().CanReview(r, review.Decision); err != nil {
		return domain.SignalRecord{}, err
	}
	if r.State == domain.StateApproved && review.Decision == domain.DecisionApprove {
		return domain.SignalRecord{}, domain.ErrInvalidState
	}
	if r.State != domain.StatePending && r.State != domain.StateReturned && !(r.State == domain.StateApproved && review.Decision == domain.DecisionReturn) {
		return domain.SignalRecord{}, domain.ErrInvalidState
	}
	if review.Decision != domain.DecisionApprove && review.Decision != domain.DecisionReturn {
		return domain.SignalRecord{}, fmt.Errorf("decision: %w", domain.ErrInvalidInput)
	}
	r.State = review.TargetState()
	r.UpdatedAt = s.clock.Now()
	if err = s.repo.Replace(ctx, r); err != nil {
		return domain.SignalRecord{}, err
	}
	return r, nil
}
