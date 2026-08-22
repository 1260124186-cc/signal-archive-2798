package policy

import (
	"example.com/signalarchive/internal/domain"
	"fmt"
	"strings"
	"time"
)

type Rules struct {
	MaxTitle   int
	MaxSummary int
	MaxTags    int
	MaxFuture  time.Duration
}

func DefaultRules() Rules {
	return Rules{MaxTitle: 140, MaxSummary: 2000, MaxTags: 20, MaxFuture: 24 * time.Hour}
}
func (r Rules) Validate(record domain.SignalRecord, now time.Time) error {
	if err := r.ValidateIdentity(record); err != nil {
		return err
	}
	if err := r.ValidateText(record); err != nil {
		return err
	}
	if err := r.ValidateLabels(record); err != nil {
		return err
	}
	if err := r.ValidateTime(record, now); err != nil {
		return err
	}
	return nil
}
func (r Rules) ValidateIdentity(record domain.SignalRecord) error {
	if strings.TrimSpace(record.Source) == "" {
		return fmt.Errorf("source required")
	}
	if strings.TrimSpace(record.Place) == "" {
		return fmt.Errorf("place required")
	}
	return nil
}
func (r Rules) ValidateText(record domain.SignalRecord) error {
	if strings.TrimSpace(record.Title) == "" {
		return fmt.Errorf("title required")
	}
	if len([]rune(record.Title)) > r.MaxTitle {
		return fmt.Errorf("title too long")
	}
	if len([]rune(record.Summary)) > r.MaxSummary {
		return fmt.Errorf("summary too long")
	}
	return nil
}
func (r Rules) ValidateLabels(record domain.SignalRecord) error {
	if len(record.Tags) == 0 {
		return fmt.Errorf("at least one tag required")
	}
	if len(record.Tags) > r.MaxTags {
		return fmt.Errorf("too many tags")
	}
	seen := map[string]bool{}
	for _, tag := range record.Tags {
		tag = strings.TrimSpace(tag)
		if tag == "" {
			return fmt.Errorf("empty tag")
		}
		if seen[tag] {
			return fmt.Errorf("duplicate tag")
		}
		seen[tag] = true
	}
	return nil
}
func (r Rules) ValidateTime(record domain.SignalRecord, now time.Time) error {
	if record.ObservedAt.IsZero() {
		return fmt.Errorf("observed time required")
	}
	if record.ObservedAt.After(now.Add(r.MaxFuture)) {
		return fmt.Errorf("observed time too far in future")
	}
	return nil
}
func (r Rules) CanReview(record domain.SignalRecord, decision domain.Decision) error {
	if record.State != domain.StatePending && record.State != domain.StateReturned && !(record.State == domain.StateApproved && decision == domain.DecisionReturn) {
		return domain.ErrInvalidState
	}
	if decision != domain.DecisionApprove && decision != domain.DecisionReturn {
		return fmt.Errorf("unsupported decision")
	}
	return nil
}
func (r Rules) CanExport(record domain.SignalRecord) bool {
	return record.State == domain.StateApproved || record.State == domain.StateReturned
}
func (r Rules) NormalizeSource(value string) string { return strings.ToLower(strings.TrimSpace(value)) }
func (r Rules) NormalizePlace(value string) string  { return strings.ToLower(strings.TrimSpace(value)) }
func (r Rules) NormalizeTag(value string) string    { return strings.ToLower(strings.TrimSpace(value)) }
func (r Rules) NormalizeRecord(record domain.SignalRecord) domain.SignalRecord {
	out := record.Clone()
	out.Source = r.NormalizeSource(out.Source)
	out.Place = r.NormalizePlace(out.Place)
	for i, tag := range out.Tags {
		out.Tags[i] = r.NormalizeTag(tag)
	}
	return out
}
