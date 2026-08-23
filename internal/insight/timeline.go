package insight

import (
	"sort"
	"strings"
	"time"

	"example.com/signalarchive/internal/domain"
)

type TimelinePoint struct {
	Key       string         `json:"key"`
	Count     int            `json:"count"`
	States    map[string]int `json:"states"`
	Sources   []string       `json:"sources"`
	Places    []string       `json:"places"`
	TagCount  int            `json:"tag_count"`
	FirstSeen time.Time      `json:"first_seen"`
	LastSeen  time.Time      `json:"last_seen"`
}

type Timeline struct {
	Points []TimelinePoint `json:"points"`
	Total  int             `json:"total"`
}

func BuildTimeline(rows []domain.SignalRecord, location *time.Location) Timeline {
	if location == nil {
		location = time.UTC
	}
	groups := make(map[string][]domain.SignalRecord)
	for _, row := range rows {
		key := row.ObservedAt.In(location).Format("2006-01-02")
		groups[key] = append(groups[key], row.Clone())
	}
	keys := make([]string, 0, len(groups))
	for key := range groups {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	points := make([]TimelinePoint, 0, len(keys))
	for _, key := range keys {
		points = append(points, makePoint(key, groups[key]))
	}
	return Timeline{Points: points, Total: len(rows)}
}

func makePoint(key string, rows []domain.SignalRecord) TimelinePoint {
	point := TimelinePoint{Key: key, Count: len(rows), States: map[string]int{}}
	sources := map[string]struct{}{}
	places := map[string]struct{}{}
	var first, last time.Time
	for index, row := range rows {
		point.States[string(row.State)]++
		sources[row.Source] = struct{}{}
		places[row.Place] = struct{}{}
		point.TagCount += len(row.Tags)
		if index == 0 || row.ObservedAt.Before(first) {
			first = row.ObservedAt
		}
		if index == 0 || row.ObservedAt.After(last) {
			last = row.ObservedAt
		}
	}
	point.Sources = stringKeys(sources)
	point.Places = stringKeys(places)
	point.FirstSeen = first
	point.LastSeen = last
	return point
}

func stringKeys(values map[string]struct{}) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		if strings.TrimSpace(key) == "" {
			continue
		}
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	return keys
}

func MergeTimelines(left, right Timeline) Timeline {
	rows := make(map[string]TimelinePoint, len(left.Points)+len(right.Points))
	for _, point := range left.Points {
		rows[point.Key] = clonePoint(point)
	}
	for _, point := range right.Points {
		if current, ok := rows[point.Key]; ok {
			rows[point.Key] = mergePoint(current, point)
		} else {
			rows[point.Key] = clonePoint(point)
		}
	}
	keys := make([]string, 0, len(rows))
	for key := range rows {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	points := make([]TimelinePoint, 0, len(keys))
	for _, key := range keys {
		points = append(points, rows[key])
	}
	return Timeline{Points: points, Total: left.Total + right.Total}
}

func clonePoint(point TimelinePoint) TimelinePoint {
	copy := point
	copy.States = map[string]int{}
	for key, value := range point.States {
		copy.States[key] = value
	}
	copy.Sources = append([]string(nil), point.Sources...)
	copy.Places = append([]string(nil), point.Places...)
	return copy
}

func mergePoint(left, right TimelinePoint) TimelinePoint {
	merged := clonePoint(left)
	merged.Count += right.Count
	merged.TagCount += right.TagCount
	for key, value := range right.States {
		merged.States[key] += value
	}
	merged.Sources = mergeStrings(merged.Sources, right.Sources)
	merged.Places = mergeStrings(merged.Places, right.Places)
	if merged.FirstSeen.IsZero() || (!right.FirstSeen.IsZero() && right.FirstSeen.Before(merged.FirstSeen)) {
		merged.FirstSeen = right.FirstSeen
	}
	if right.LastSeen.After(merged.LastSeen) {
		merged.LastSeen = right.LastSeen
	}
	return merged
}

func mergeStrings(left, right []string) []string {
	seen := map[string]struct{}{}
	for _, value := range left {
		seen[value] = struct{}{}
	}
	for _, value := range right {
		seen[value] = struct{}{}
	}
	return sortedList(seen)
}

func sortedList(values map[string]struct{}) []string {
	result := make([]string, 0, len(values))
	for value := range values {
		if value != "" {
			result = append(result, value)
		}
	}
	if len(result) > 1 {
		sort.Strings(result)
	}
	return result
}

func FilterTimeline(timeline Timeline, prefix string) Timeline {
	prefix = strings.TrimSpace(prefix)
	if prefix == "" {
		return timeline
	}
	points := make([]TimelinePoint, 0, len(timeline.Points))
	for _, point := range timeline.Points {
		if strings.HasPrefix(point.Key, prefix) {
			points = append(points, clonePoint(point))
		}
	}
	return Timeline{Points: points, Total: totalPoints(points)}
}

func totalPoints(points []TimelinePoint) int {
	total := 0
	for _, point := range points {
		total += point.Count
	}
	return total
}

func TimelineRange(timeline Timeline) (time.Time, time.Time) {
	var first, last time.Time
	for _, point := range timeline.Points {
		if first.IsZero() || point.FirstSeen.Before(first) {
			first = point.FirstSeen
		}
		if point.LastSeen.After(last) {
			last = point.LastSeen
		}
	}
	return first, last
}

func TimelineLabels(timeline Timeline) []string {
	labels := make([]string, 0, len(timeline.Points))
	for _, point := range timeline.Points {
		labels = append(labels, point.Key)
	}
	return labels
}

func TimelineCounts(timeline Timeline) []int {
	counts := make([]int, 0, len(timeline.Points))
	for _, point := range timeline.Points {
		counts = append(counts, point.Count)
	}
	return counts
}

func TimelineStateTotal(timeline Timeline, state domain.State) int {
	total := 0
	for _, point := range timeline.Points {
		total += point.States[string(state)]
	}
	return total
}

func TimelineTagTotal(timeline Timeline) int {
	total := 0
	for _, point := range timeline.Points {
		total += point.TagCount
	}
	return total
}

func TimelineHasKey(timeline Timeline, key string) bool {
	for _, point := range timeline.Points {
		if point.Key == key {
			return true
		}
	}
	return false
}

func TimelinePointAt(timeline Timeline, key string) (TimelinePoint, bool) {
	for _, point := range timeline.Points {
		if point.Key == key {
			return clonePoint(point), true
		}
	}
	return TimelinePoint{}, false
}
