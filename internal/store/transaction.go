package store

import (
	"context"
	"example.com/signalarchive/internal/domain"
	"fmt"
)

type Txn struct {
	repo    Repository
	pending []domain.SignalRecord
}

func Begin(repo Repository) *Txn              { return &Txn{repo: repo} }
func (t *Txn) Add(record domain.SignalRecord) { t.pending = append(t.pending, record.Clone()) }
func (t *Txn) Commit(ctx context.Context) error {
	for _, record := range t.pending {
		if err := t.repo.Put(ctx, record); err != nil {
			return fmt.Errorf("commit record: %w", err)
		}
	}
	t.pending = nil
	return nil
}
func (t *Txn) Rollback() { t.pending = nil }
