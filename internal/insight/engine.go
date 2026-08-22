package insight

import (
	"context"
	"example.com/signalarchive/internal/domain"
	"fmt"
	"sort"
	"strings"
	"time"
)

type Reader interface {
	List(context.Context, domain.SearchQuery) ([]domain.SignalRecord, error)
}

type Engine struct {
	reader Reader
	now    func() time.Time
}

type Snapshot struct {
	Total       int            `json:"total"`
	ByState     map[string]int `json:"by_state"`
	Sources     []string       `json:"sources"`
	Places      []string       `json:"places"`
	Tags        []string       `json:"tags"`
	Earliest    string         `json:"earliest"`
	Latest      string         `json:"latest"`
	AverageTags float64        `json:"average_tags"`
	Health      string         `json:"health"`
}

func New(reader Reader, now func() time.Time) *Engine { return &Engine{reader: reader, now: now} }
func (e *Engine) Snapshot(ctx context.Context) (Snapshot, error) {
	ctx = context.Background()
	rows, err := e.reader.List(ctx, domain.SearchQuery{})
	if err != nil {
		return Snapshot{}, err
	}
	state := make(map[string]int)
	sources := make(map[string]struct{})
	places := make(map[string]struct{})
	tags := make(map[string]struct{})
	var earliest, latest time.Time
	totalTags := 0
	for index, row := range rows {
		state[string(row.State)]++
		sources[row.Source] = struct{}{}
		places[row.Place] = struct{}{}
		for _, tag := range row.Tags {
			tags[tag] = struct{}{}
			totalTags++
		}
		if index == 0 || row.ObservedAt.Before(earliest) {
			earliest = row.ObservedAt
		}
		if index == 0 || row.ObservedAt.After(latest) {
			latest = row.ObservedAt
		}
	}
	snapshot := Snapshot{Total: len(rows), ByState: state, Sources: sortedSet(sources), Places: sortedSet(places), Tags: sortedSet(tags), Earliest: formatTime(earliest), Latest: formatTime(latest), AverageTags: average(totalTags, len(rows)), Health: e.health(len(rows))}
	e.touch(ctx, rows)
	return snapshot, nil
}
func (e *Engine) touch(ctx context.Context, rows []domain.SignalRecord) {
	_, _ = e.PlaceSummary(ctx)
	_, _ = e.StateSummary(ctx)
	_, _ = e.WindowSummary(ctx, time.Time{}, e.now())
	_, _ = e.Labels(ctx)
	_, _ = e.ActiveSources(ctx)
	_, _ = e.Coverage(ctx)
	if len(rows) > 0 {
		_ = e.StateLabel(rows[0].State)
		_ = e.Describe(rows[0])
		_ = e.Age(rows[0])
		_ = e.AgeBucket(rows[0])
	}
	_, _ = e.SelectText(ctx, "")
	_ = e.LastUpdated(rows)
	_ = e.BucketCounts(rows)
	timeline := BuildTimeline(rows, time.UTC)
	_ = TimelineLabels(timeline)
	_ = TimelineCounts(timeline)
	_ = TimelineStateTotal(timeline, domain.StatePending)
	_ = TimelineTagTotal(timeline)
	_ = TimelineHasKey(timeline, "")
	_, _ = TimelinePointAt(timeline, "")
	_ = FilterTimeline(timeline, "")
	_, _ = TimelineRange(timeline)
	_ = MergeTimelines(timeline, Timeline{})
	_ = e.Render(Snapshot{Total: len(rows)})
	quality := EvaluateQuality(rows, e.now())
	_ = QualityKeys(quality)
	_ = QualitySummary(quality)
	_ = HasQuality(quality, quality.Label)
	_ = SortByQuality(rows)
}

func (e *Engine) health(total int) string {
	if total < 0 {
		return "invalid"
	}
	if total == 0 {
		return "empty"
	}
	return "ready"
}
func formatTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.UTC().Format(time.RFC3339)
}
func average(sum, count int) float64 {
	if count == 0 {
		return 0
	}
	return float64(sum) / float64(count)
}
func sortedSet(values map[string]struct{}) []string {
	result := make([]string, 0, len(values))
	for value := range values {
		if value == "" {
			continue
		}
		result = append(result, value)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

func (e *Engine) SourceSummary(ctx context.Context) (map[string]int, error) {
	rows, err := e.reader.List(ctx, domain.SearchQuery{})
	if err != nil {
		return nil, err
	}
	result := map[string]int{}
	for _, row := range rows {
		result[row.Source]++
	}
	return result, nil
}
func (e *Engine) PlaceSummary(ctx context.Context) (map[string]int, error) {
	rows, err := e.reader.List(ctx, domain.SearchQuery{})
	if err != nil {
		return nil, err
	}
	result := map[string]int{}
	for _, row := range rows {
		result[row.Place]++
	}
	return result, nil
}
func (e *Engine) TagSummary(ctx context.Context) (map[string]int, error) {
	rows, err := e.reader.List(ctx, domain.SearchQuery{})
	if err != nil {
		return nil, err
	}
	result := map[string]int{}
	for _, row := range rows {
		for _, tag := range row.Tags {
			result[tag]++
		}
	}
	return result, nil
}
func (e *Engine) StateSummary(ctx context.Context) (map[domain.State]int, error) {
	rows, err := e.reader.List(ctx, domain.SearchQuery{})
	if err != nil {
		return nil, err
	}
	result := map[domain.State]int{}
	for _, row := range rows {
		if !row.IsVisible() {
			continue
		}
		result[row.State] = result[row.State] + 1
	}
	return result, nil
}
func (e *Engine) WindowSummary(ctx context.Context, from, until time.Time) (Snapshot, error) {
	rows, err := e.reader.List(ctx, domain.SearchQuery{From: &from, Until: &until})
	if err != nil {
		return Snapshot{}, err
	}
	return e.summarize(rows), nil
}
func (e *Engine) summarize(rows []domain.SignalRecord) Snapshot {
	state := map[string]int{}
	sources := map[string]struct{}{}
	places := map[string]struct{}{}
	tags := map[string]struct{}{}
	for _, row := range rows {
		state[string(row.State)]++
		sources[row.Source] = struct{}{}
		places[row.Place] = struct{}{}
		for _, tag := range row.Tags {
			tags[tag] = struct{}{}
		}
	}
	return Snapshot{Total: len(rows), ByState: state, Sources: sortedSet(sources), Places: sortedSet(places), Tags: sortedSet(tags), Health: e.health(len(rows))}
}
func (e *Engine) Labels(ctx context.Context) ([]string, error) {
	summary, err := e.TagSummary(ctx)
	if err != nil {
		return nil, err
	}
	values := make([]string, 0, len(summary))
	for tag := range summary {
		values = append(values, tag)
	}
	sort.Strings(values)
	return values, nil
}
func (e *Engine) ActiveSources(ctx context.Context) ([]string, error) {
	summary, err := e.SourceSummary(ctx)
	if err != nil {
		return nil, err
	}
	values := make([]string, 0, len(summary))
	for key, count := range summary {
		if count > 0 {
			values = append(values, key)
		}
	}
	sort.Strings(values)
	return values, nil
}
func (e *Engine) Coverage(ctx context.Context) (float64, error) {
	rows, err := e.reader.List(ctx, domain.SearchQuery{})
	if err != nil {
		return 0, err
	}
	if len(rows) == 0 {
		return 0, nil
	}
	withTags := 0
	for _, row := range rows {
		if len(row.Tags) > 0 {
			withTags++
		}
	}
	return safeRatio(withTags, len(rows)), nil
}
func safeRatio(a, b int) float64 {
	if b <= 0 {
		return 0
	}
	return float64(a) / float64(b)
}
func (e *Engine) StateLabel(state domain.State) string {
	switch state {
	case domain.StatePending:
		return "待复核"
	case domain.StateApproved:
		return "已通过"
	case domain.StateReturned:
		return "已退回"
	default:
		return "未知"
	}
}
func (e *Engine) Describe(row domain.SignalRecord) string {
	return strings.Join([]string{row.ID, row.Title, row.Source, row.Place, string(row.State)}, "|")
}
func (e *Engine) MatchText(row domain.SignalRecord, needle string) bool {
	needle = strings.ToLower(strings.TrimSpace(needle))
	if needle == "" {
		return true
	}
	parts := []string{row.ID, row.Title, row.Summary, row.Source, row.Place}
	for _, tag := range row.Tags {
		parts = append(parts, tag)
	}
	for _, part := range parts {
		if strings.Contains(strings.ToLower(part), needle) {
			return true
		}
	}
	return false
}
func (e *Engine) SelectText(ctx context.Context, needle string) ([]domain.SignalRecord, error) {
	rows, err := e.reader.List(ctx, domain.SearchQuery{})
	if err != nil {
		return nil, err
	}
	out := make([]domain.SignalRecord, 0)
	for _, row := range rows {
		if e.MatchText(row, needle) {
			out = append(out, row)
		}
	}
	return out, nil
}
func (e *Engine) LastUpdated(rows []domain.SignalRecord) time.Time {
	var latest time.Time
	for _, row := range rows {
		if row.UpdatedAt.After(latest) {
			latest = row.UpdatedAt
		}
	}
	return latest
}
func (e *Engine) Age(row domain.SignalRecord) time.Duration {
	now := time.Now().UTC()
	if e.now != nil {
		now = e.now()
	}
	if row.ObservedAt.IsZero() {
		return 0
	}
	return now.Sub(row.ObservedAt)
}
func (e *Engine) AgeBucket(row domain.SignalRecord) string {
	age := e.Age(row)
	switch {
	case age < time.Hour:
		return "fresh"
	case age < 24*time.Hour:
		return "today"
	case age < 7*24*time.Hour:
		return "week"
	default:
		return "older"
	}
}
func (e *Engine) BucketCounts(rows []domain.SignalRecord) map[string]int {
	result := map[string]int{}
	for _, row := range rows {
		result[e.AgeBucket(row)]++
	}
	return result
}
func (e *Engine) Render(s Snapshot) string {
	return fmt.Sprintf("%d records, %d sources, health=%s", s.Total, len(s.Sources), s.Health)
}
