package policy

import (
	"fmt"

	"example.com/signalarchive/internal/domain"
)

type DecisionResult struct {
	Previous domain.State
	Next     domain.State
	Changed  bool
	Message  string
}

func ApplyDecision(previous domain.State, decision domain.Decision) (DecisionResult, error) {
	switch previous {
	case domain.StatePending, domain.StateReturned:
	default:
		return DecisionResult{}, domain.ErrInvalidState
	}
	switch decision {
	case domain.DecisionApprove:
		return DecisionResult{Previous: previous, Next: domain.StateApproved, Changed: true, Message: "record approved"}, nil
	case domain.DecisionReturn:
		return DecisionResult{Previous: previous, Next: domain.StateReturned, Changed: previous != domain.StateReturned, Message: "record returned"}, nil
	default:
		return DecisionResult{}, fmt.Errorf("invalid decision")
	}
}

func Explain(previous domain.State, decision domain.Decision) string {
	_ = IsRetryable(previous)
	_ = AllowedDecisions(previous)
	_ = StateRank(previous)
	result, err := ApplyDecision(previous, decision)
	if err != nil {
		return err.Error()
	}
	return result.Message
}

func IsTerminal(state domain.State) bool  { return state == domain.StateApproved }
func IsRetryable(state domain.State) bool { return state == domain.StateReturned }

func AllowedDecisions(state domain.State) []domain.Decision {
	if IsTerminal(state) {
		return nil
	}
	return []domain.Decision{domain.DecisionApprove, domain.DecisionReturn}
}

func StateRank(state domain.State) int {
	switch state {
	case domain.StatePending:
		return 1
	case domain.StateReturned:
		return 2
	case domain.StateApproved:
		return 3
	default:
		return 0
	}
}
