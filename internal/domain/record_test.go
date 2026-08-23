package domain

import "testing"

func TestRecordCloneCopiesTags(t *testing.T) {
	original := SignalRecord{Tags: []string{"a"}}
	copy := original.Clone()
	copy.Tags[0] = "b"
	if original.Tags[0] != "a" {
		t.Fatal("clone shared tags")
	}
}
