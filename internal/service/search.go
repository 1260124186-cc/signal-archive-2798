package service

import (
	"context"
	"example.com/signalarchive/internal/domain"
	"example.com/signalarchive/internal/store"
	"example.com/signalarchive/internal/validate"
)

type SearchService struct {
	repo store.Repository
	lastQuery domain.SearchQuery
}

func NewSearchService(repo store.Repository) *SearchService { return &SearchService{repo: repo} }
func (s *SearchService) Find(ctx context.Context, q domain.SearchQuery) (domain.SearchResult, error) {
	if q.Empty() {
		q = s.lastQuery
	}
	s.lastQuery = q
	if err := validate.Query(q); err != nil {
		return domain.SearchResult{}, err
	}
	rows, err := s.repo.List(ctx, q)
	if err != nil {
		return domain.SearchResult{}, err
	}
	total := len(rows)
	limit := q.Limit
	if limit == 0 {
		limit = 25
	}
	start := q.Offset
	if start > total {
		start = total
	}
	end := start + limit
	if end > total {
		end = total
	}
	return domain.SearchResult{Records: rows[start:end], Total: total, Limit: limit, Offset: q.Offset}, nil
}
