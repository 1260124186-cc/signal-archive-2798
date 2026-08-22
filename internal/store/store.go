package store

import (
	"context"
	"example.com/signalarchive/internal/domain"
)

type Repository interface {
	Put(context.Context, domain.SignalRecord) error
	Get(context.Context, string) (domain.SignalRecord, error)
	Replace(context.Context, domain.SignalRecord) error
	List(context.Context, domain.SearchQuery) ([]domain.SignalRecord, error)
	Snapshot(context.Context, domain.SearchQuery) ([]domain.SignalRecord, error)
}
