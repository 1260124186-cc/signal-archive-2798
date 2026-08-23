package validate

import (
	"example.com/signalarchive/internal/domain"
	"testing"
	"time"
)

func TestRecordInput(t *testing.T) {
	if err := RecordInput("t", "s", "src", "p", []string{"a"}); err != nil {
		t.Fatal(err)
	}
	if RecordInput("", "s", "src", "p", []string{"a"}) == nil {
		t.Fatal("expected title error")
	}
}
func TestQueryRange(t *testing.T) {
	a := time.Now()
	b := a.Add(time.Hour)
	if err := Query(domain.SearchQuery{From: &b, Until: &a}); err == nil {
		t.Fatal("expected range error")
	}
}
