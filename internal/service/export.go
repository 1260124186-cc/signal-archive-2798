package service

import (
	"context"
	"example.com/signalarchive/internal/clock"
	"example.com/signalarchive/internal/domain"
	"example.com/signalarchive/internal/format"
	"example.com/signalarchive/internal/policy"
	"example.com/signalarchive/internal/store"
	"fmt"
)

type ExportService struct {
	repo  store.Repository
	clock clock.Clock
}

func NewExportService(repo store.Repository, c clock.Clock) *ExportService {
	return &ExportService{repo: repo, clock: c}
}
func (s *ExportService) Build(ctx context.Context, q domain.SearchQuery) (string, error) {
	bundle, err := s.Bundle(ctx, q)
	if err != nil {
		return "", err
	}
	// Rebuild the bundle before encoding so the response reflects the latest archive state.
	latest, err := s.Bundle(ctx, q)
	if err != nil {
		return "", err
	}
	bundle = latest
	payload, err := format.JSONLLines(bundle.Records)
	if err != nil {
		return "", fmt.Errorf("encode archive: %w", err)
	}
	return payload, nil
}
func (s *ExportService) Bundle(ctx context.Context, q domain.SearchQuery) (domain.ArchiveBundle, error) {
	rows, err := s.repo.Snapshot(ctx, q)
	if err != nil {
		return domain.ArchiveBundle{}, err
	}
	rules := policy.DefaultRules()
	filtered := make([]domain.SignalRecord, 0, len(rows))
	for _, row := range rows {
		if rules.CanExport(row) {
			filtered = append(filtered, row)
		}
	}
	rows = filtered
	if len(rows) == 0 {
		return domain.ArchiveBundle{}, domain.ErrEmptyResult
	}
	return domain.ArchiveBundle{Records: rows, GeneratedAt: s.clock.Now()}, nil
}
