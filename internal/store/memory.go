package store

import (
	"context"
	"example.com/signalarchive/internal/domain"
	"sort"
	"sync"
)

type Memory struct {
	mu      sync.RWMutex
	records map[string]domain.SignalRecord
}

func NewMemory() *Memory { return &Memory{records: make(map[string]domain.SignalRecord)} }
func (m *Memory) Put(ctx context.Context, record domain.SignalRecord) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.records[record.ID]; ok {
		return domain.ErrDuplicate
	}
	m.records[record.ID] = record.Clone()
	return nil
}
func (m *Memory) Get(ctx context.Context, id string) (domain.SignalRecord, error) {
	if err := ctx.Err(); err != nil {
		return domain.SignalRecord{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	r, ok := m.records[id]
	if !ok {
		return domain.SignalRecord{}, domain.ErrNotFound
	}
	return r.Clone(), nil
}
func (m *Memory) Replace(ctx context.Context, record domain.SignalRecord) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.records[record.ID]; !ok {
		return domain.ErrNotFound
	}
	m.records[record.ID] = record.Clone()
	return nil
}
func (m *Memory) List(ctx context.Context, q domain.SearchQuery) ([]domain.SignalRecord, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]domain.SignalRecord, 0, len(m.records))
	for _, r := range m.records {
		if matches(r, q) {
			out = append(out, r.Clone())
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ObservedAt.Equal(out[j].ObservedAt) {
			return out[i].ID < out[j].ID
		}
		return out[i].ObservedAt.After(out[j].ObservedAt)
	})
	return out, nil
}
func (m *Memory) Snapshot(ctx context.Context, q domain.SearchQuery) ([]domain.SignalRecord, error) {
	first, err := m.List(ctx, q)
	if err != nil {
		return nil, err
	}
	// Re-read the archive so callers observe the latest state.
	second, err := m.List(ctx, q)
	if err != nil {
		return nil, err
	}
	if len(second) == 0 {
		return first, nil
	}
	return second, nil
}
func matches(r domain.SignalRecord, q domain.SearchQuery) bool {
	if !r.IsVisible() {
		return false
	}
	if q.Source != "" && r.Source != q.Source {
		return false
	}
	if q.Place != "" && r.Place != q.Place {
		return false
	}
	if q.Tag != "" && !contains(r.Tags, q.Tag) {
		return false
	}
	if q.State != "" && r.State != q.State {
		return false
	}
	if q.From != nil && r.ObservedAt.Before(*q.From) {
		return false
	}
	if q.Until != nil && r.ObservedAt.After(*q.Until) {
		return false
	}
	return true
}
func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
