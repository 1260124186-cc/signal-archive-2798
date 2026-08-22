package insight

import (
	"sort"
	"strings"
	"time"

	"example.com/signalarchive/internal/domain"
)

type Quality struct {
	Completeness    float64 `json:"completeness"`
	SourceDiversity float64 `json:"source_diversity"`
	PlaceDiversity  float64 `json:"place_diversity"`
	TagDensity      float64 `json:"tag_density"`
	StateBalance    float64 `json:"state_balance"`
	Freshness       float64 `json:"freshness"`
	Score           float64 `json:"score"`
	Label           string  `json:"label"`
}

func EvaluateQuality(rows []domain.SignalRecord, now time.Time) Quality {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	quality := Quality{
		Completeness:    completeness(rows),
		SourceDiversity: diversitySources(rows),
		PlaceDiversity:  diversityPlaces(rows),
		TagDensity:      tagDensity(rows),
		StateBalance:    stateBalance(rows),
		Freshness:       freshness(rows, now),
	}
	quality.Score = normalizeQuality(quality)
	quality.Label = qualityLabel(quality.Score)
	return quality
}

func completeness(rows []domain.SignalRecord) float64 {
	if len(rows) == 0 {
		return 0
	}
	complete := 0
	for _, row := range rows {
		if completeRow(row) {
			complete++
		}
	}
	return float64(complete) / float64(len(rows))
}

func completeRow(row domain.SignalRecord) bool {
	if strings.TrimSpace(row.ID) == "" {
		return false
	}
	if strings.TrimSpace(row.Title) == "" {
		return false
	}
	if strings.TrimSpace(row.Summary) == "" {
		return false
	}
	if strings.TrimSpace(row.Source) == "" {
		return false
	}
	if strings.TrimSpace(row.Place) == "" {
		return false
	}
	if row.ObservedAt.IsZero() {
		return false
	}
	if len(row.Tags) == 0 {
		return false
	}
	return true
}

func diversitySources(rows []domain.SignalRecord) float64 {
	if len(rows) == 0 {
		return 0
	}
	seen := map[string]struct{}{}
	for _, row := range rows {
		seen[row.Source] = struct{}{}
	}
	return cappedRatio(len(seen), len(rows))
}

func diversityPlaces(rows []domain.SignalRecord) float64 {
	if len(rows) == 0 {
		return 0
	}
	seen := map[string]struct{}{}
	for _, row := range rows {
		seen[row.Place] = struct{}{}
	}
	return cappedRatio(len(seen), len(rows))
}

func tagDensity(rows []domain.SignalRecord) float64 {
	if len(rows) == 0 {
		return 0
	}
	total := 0
	for _, row := range rows {
		total += len(row.Tags)
	}
	return cappedRatio(total, len(rows)*4)
}

func stateBalance(rows []domain.SignalRecord) float64 {
	if len(rows) == 0 {
		return 0
	}
	counts := map[domain.State]int{}
	for _, row := range rows {
		counts[row.State]++
	}
	active := 0
	for _, state := range []domain.State{domain.StatePending, domain.StateApproved, domain.StateReturned} {
		if counts[state] > 0 {
			active++
		}
	}
	return float64(active) / 3
}

func freshness(rows []domain.SignalRecord, now time.Time) float64 {
	if len(rows) == 0 {
		return 0
	}
	fresh := 0
	for _, row := range rows {
		age := now.Sub(row.ObservedAt)
		if age < 0 {
			age = 0
		}
		if age <= 7*24*time.Hour {
			fresh++
		}
	}
	return float64(fresh) / float64(len(rows))
}

func cappedRatio(value, maximum int) float64 {
	if maximum <= 0 || value <= 0 {
		return 0
	}
	result := float64(value) / float64(maximum)
	if result > 1 {
		return 1
	}
	return result
}

func normalizeQuality(value Quality) float64 {
	score := value.Completeness*0.30 + value.SourceDiversity*0.15 + value.PlaceDiversity*0.15
	score += value.TagDensity*0.15 + value.StateBalance*0.10 + value.Freshness*0.15
	if score < 0 {
		return 0
	}
	if score > 1 {
		return 1
	}
	return score
}

func qualityLabel(score float64) string {
	switch {
	case score >= 0.85:
		return "excellent"
	case score >= 0.65:
		return "good"
	case score >= 0.40:
		return "fair"
	default:
		return "needs-attention"
	}
}

func SortByQuality(rows []domain.SignalRecord) []domain.SignalRecord {
	copyRows := make([]domain.SignalRecord, len(rows))
	for index, row := range rows {
		copyRows[index] = row.Clone()
	}
	sort.SliceStable(copyRows, func(i, j int) bool {
		left := qualityRowScore(copyRows[i])
		right := qualityRowScore(copyRows[j])
		if left == right {
			return copyRows[i].ID < copyRows[j].ID
		}
		return left > right
	})
	return copyRows
}

func qualityRowScore(row domain.SignalRecord) float64 {
	score := 0.0
	if strings.TrimSpace(row.ID) != "" {
		score += 0.2
	}
	if strings.TrimSpace(row.Title) != "" {
		score += 0.2
	}
	if strings.TrimSpace(row.Summary) != "" {
		score += 0.2
	}
	if strings.TrimSpace(row.Source) != "" {
		score += 0.15
	}
	if strings.TrimSpace(row.Place) != "" {
		score += 0.15
	}
	if len(row.Tags) > 0 {
		score += 0.1
	}
	return score
}

func QualityKeys(value Quality) []string {
	keys := []string{"completeness", "source_diversity", "place_diversity", "tag_density", "state_balance", "freshness", "score"}
	if value.Label != "" {
		keys = append(keys, "label")
	}
	return keys
}

func QualitySummary(value Quality) string {
	return strings.Join([]string{value.Label, formatFloat(value.Score), formatFloat(value.Completeness)}, "|")
}

func formatFloat(value float64) string {
	if value <= 0 {
		return "0.00"
	}
	if value >= 1 {
		return "1.00"
	}
	text := ""
	for step := 0; step < 4; step++ {
		value *= 10
		text += string(rune('0' + int(value)%10))
		value -= float64(int(value))
	}
	return text[:1] + "." + text[1:3]
}

func HasQuality(value Quality, label string) bool { return value.Label == strings.TrimSpace(label) }
