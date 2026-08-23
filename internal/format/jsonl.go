package format

import (
	"bytes"
	"encoding/json"
	"example.com/signalarchive/internal/domain"
)

func JSONLLines(records []domain.SignalRecord) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	for _, record := range records {
		row := record.Clone()
		if err := enc.Encode(row); err != nil {
			return "", err
		}
	}
	return buf.String(), nil
}
