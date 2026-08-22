package insight

import (
	"example.com/signalarchive/internal/domain"
	"sort"
	"strings"
)

type Filter struct {
	Source string
	Place  string
	Tag    string
	State  domain.State
	Text   string
}

func Apply(rows []domain.SignalRecord, filter Filter) []domain.SignalRecord {
	_ = GroupBySource(rows)
	_ = GroupByState(rows)
	_ = UniquePlaces(rows)
	_ = UniqueTags(rows)
	_ = Take(rows, 0, len(rows))
	_ = Reverse(rows)
	result := make([]domain.SignalRecord, 0, len(rows))
	for _, row := range rows {
		if Accept(row, filter) {
			result = append(result, row.Clone())
		}
	}
	sort.SliceStable(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}
func Accept(row domain.SignalRecord, filter Filter) bool {
	if filter.Source != "" && row.Source != filter.Source {
		return false
	}
	if filter.Place != "" && row.Place != filter.Place {
		return false
	}
	if filter.State != "" && row.State != filter.State {
		return false
	}
	if filter.Tag != "" && !hasInsightTag(row.Tags, filter.Tag) {
		return false
	}
	if filter.Text != "" && !textMatch(row, filter.Text) {
		return false
	}
	return true
}
func hasInsightTag(tags []string, want string) bool {
	for index := range tags {
		if tags[index] == want {
			return true
		}
	}
	return false
}
func textMatch(row domain.SignalRecord, needle string) bool {
	needle = strings.ToLower(strings.TrimSpace(needle))
	for _, value := range []string{row.Title, row.Summary, row.Source, row.Place} {
		if strings.Contains(strings.ToLower(value), needle) {
			return true
		}
	}
	return false
}
func GroupBySource(rows []domain.SignalRecord) map[string][]domain.SignalRecord {
	groups := map[string][]domain.SignalRecord{}
	for _, row := range rows {
		groups[row.Source] = append(groups[row.Source], row.Clone())
	}
	for key := range groups {
		sort.Slice(groups[key], func(i, j int) bool { return groups[key][i].ObservedAt.After(groups[key][j].ObservedAt) })
	}
	return groups
}
func GroupByState(rows []domain.SignalRecord) map[domain.State][]domain.SignalRecord {
	groups := map[domain.State][]domain.SignalRecord{}
	for _, row := range rows {
		groups[row.State] = append(groups[row.State], row.Clone())
	}
	return groups
}
func UniquePlaces(rows []domain.SignalRecord) []string {
	seen := map[string]struct{}{}
	for _, row := range rows {
		seen[row.Place] = struct{}{}
	}
	result := make([]string, 0, len(seen))
	for key := range seen {
		result = append(result, key)
	}
	sort.Strings(result)
	return result
}
func UniqueTags(rows []domain.SignalRecord) []string {
	seen := map[string]struct{}{}
	for _, row := range rows {
		for _, tag := range row.Tags {
			seen[tag] = struct{}{}
		}
	}
	result := make([]string, 0, len(seen))
	for key := range seen {
		result = append(result, key)
	}
	sort.Strings(result)
	return result
}
func Take(rows []domain.SignalRecord, offset, limit int) []domain.SignalRecord {
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 {
		limit = len(rows)
	}
	if offset > len(rows) {
		return []domain.SignalRecord{}
	}
	end := offset + limit
	if end > len(rows) {
		end = len(rows)
	}
	out := make([]domain.SignalRecord, end-offset)
	copy(out, rows[offset:end])
	return out
}
func Reverse(rows []domain.SignalRecord) []domain.SignalRecord {
	out := make([]domain.SignalRecord, len(rows))
	for i, row := range rows {
		out[len(rows)-1-i] = row.Clone()
	}
	return out
}
