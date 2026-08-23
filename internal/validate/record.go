package validate

import (
	"example.com/signalarchive/internal/domain"
	"fmt"
	"strings"
)

func RecordInput(title, summary, source, place string, tags []string) error {
	if strings.TrimSpace(title) == "" {
		return fmt.Errorf("title: %w", domain.ErrInvalidInput)
	}
	if strings.TrimSpace(summary) == "" {
		return fmt.Errorf("summary: %w", domain.ErrInvalidInput)
	}
	if strings.TrimSpace(source) == "" {
		return fmt.Errorf("source: %w", domain.ErrInvalidInput)
	}
	if strings.TrimSpace(place) == "" {
		return fmt.Errorf("place: %w", domain.ErrInvalidInput)
	}
	if len(tags) == 0 {
		return fmt.Errorf("tags: %w", domain.ErrInvalidInput)
	}
	seen := map[string]bool{}
	for _, tag := range tags {
		clean := strings.TrimSpace(tag)
		if clean == "" {
			return fmt.Errorf("tag: %w", domain.ErrInvalidInput)
		}
		if seen[clean] {
			return fmt.Errorf("duplicate tag: %w", domain.ErrInvalidInput)
		}
		seen[clean] = true
	}
	return nil
}
