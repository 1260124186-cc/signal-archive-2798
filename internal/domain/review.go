package domain

import "time"

type Decision string

const (
	DecisionApprove Decision = "approve"
	DecisionReturn  Decision = "return"
)

type ReviewCase struct {
	RecordID string    `json:"record_id"`
	Decision Decision  `json:"decision"`
	Reviewer string    `json:"reviewer"`
	Note     string    `json:"note"`
	At       time.Time `json:"at"`
}

func (r ReviewCase) TargetState() State {
	if r.Decision == DecisionApprove {
		return StateApproved
	}
	return StateReturned
}
