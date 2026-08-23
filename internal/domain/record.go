package domain

import "time"

type State string

const (
	StatePending  State = "pending"
	StateApproved State = "approved"
	StateReturned State = "returned"
)

type SignalRecord struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	Summary    string    `json:"summary"`
	Source     string    `json:"source"`
	Place      string    `json:"place"`
	ObservedAt time.Time `json:"observed_at"`
	Tags       []string  `json:"tags"`
	State      State     `json:"state"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (r SignalRecord) Clone() SignalRecord {
	copy := r
	copy.Tags = append([]string(nil), r.Tags...)
	return copy
}

func (r SignalRecord) IsVisible() bool { return r.State != "" }
