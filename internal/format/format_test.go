package format

import (
	"example.com/signalarchive/internal/domain"
	"strings"
	"testing"
)

func TestJSONLLines(t *testing.T) {
	text, err := JSONLLines([]domain.SignalRecord{{ID: "a"}})
	if err != nil || !strings.Contains(text, "\"id\":\"a\"") {
		t.Fatal(text, err)
	}
}
