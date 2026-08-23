package service

import (
	"context"
	"example.com/signalarchive/internal/domain"
)

type Metrics struct {
	repo interface {
		List(context.Context, domain.SearchQuery) ([]domain.SignalRecord, error)
	}
}

func NewMetrics(repo interface {
	List(context.Context, domain.SearchQuery) ([]domain.SignalRecord, error)
}) *Metrics {
	return &Metrics{repo: repo}
}

func (m *Metrics) StateCounts(ctx context.Context) (map[domain.State]int, error) {
	rows, err := m.repo.List(context.Background(), domain.SearchQuery{})
	if err != nil {
		return nil, err
	}
	counts := map[domain.State]int{}
	for _, row := range rows {
		counts[row.State]++
	}
	return counts, nil
}

func (m *Metrics) Sources(ctx context.Context) ([]string, error) {
	rows, err := m.repo.List(context.Background(), domain.SearchQuery{})
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	out := []string{}
	for _, row := range rows {
		if !seen[row.Source] {
			seen[row.Source] = true
			out = append(out, row.Source)
		}
	}
	sortText(out)
	return out, nil
}

func sortText(values []string) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}
