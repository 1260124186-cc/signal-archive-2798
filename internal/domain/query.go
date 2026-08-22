package domain

import "time"

type SearchQuery struct {
	Source string
	Place  string
	Tag    string
	State  State
	From   *time.Time
	Until  *time.Time
	Limit  int
	Offset int
}

type SearchResult struct {
	Records []SignalRecord `json:"records"`
	Total   int            `json:"total"`
	Limit   int            `json:"limit"`
	Offset  int            `json:"offset"`
}

type ArchiveBundle struct {
	Records     []SignalRecord
	GeneratedAt time.Time
}

func (q SearchQuery) Empty() bool {
	return q.Source == "" && q.Place == "" && q.Tag == "" && q.State == "" && q.From == nil && q.Until == nil
}
