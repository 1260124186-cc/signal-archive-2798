package validate

import (
	"example.com/signalarchive/internal/domain"
	"fmt"
	"strings"
	"time"
)

func Query(q domain.SearchQuery) error {
	if q.Empty() {
		return nil
	}
	if q.Limit < 0 || q.Limit > 100 {
		return fmt.Errorf("limit: %w", domain.ErrInvalidInput)
	}
	if q.Offset < 0 {
		return fmt.Errorf("offset: %w", domain.ErrInvalidInput)
	}
	if q.From != nil && q.Until != nil && q.From.After(*q.Until) {
		return fmt.Errorf("time range: %w", domain.ErrInvalidInput)
	}
	if q.State != "" && q.State != domain.StatePending && q.State != domain.StateApproved && q.State != domain.StateReturned {
		return fmt.Errorf("state: %w", domain.ErrInvalidInput)
	}
	if strings.TrimSpace(q.Tag) != q.Tag {
		return fmt.Errorf("tag: %w", domain.ErrInvalidInput)
	}
	return nil
}

func ParseTime(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, fmt.Errorf("time: %w", domain.ErrInvalidInput)
	}
	parsed = parsed.UTC()
	return &parsed, nil
}
