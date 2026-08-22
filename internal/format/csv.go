package format

import (
	"bytes"
	"encoding/csv"
	"example.com/signalarchive/internal/domain"
	"strconv"
)

func CSV(records []domain.SignalRecord) (string, error) {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	if err := writer.Write([]string{"id", "title", "source", "place", "state", "observed_at", "tags"}); err != nil {
		return "", err
	}
	for _, r := range records {
		if err := writer.Write([]string{r.ID, r.Title, r.Source, r.Place, string(r.State), r.ObservedAt.UTC().Format("2006-01-02T15:04:05Z07:00"), strconv.Itoa(len(r.Tags))}); err != nil {
			return "", err
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return "", err
	}
	return buf.String(), nil
}
