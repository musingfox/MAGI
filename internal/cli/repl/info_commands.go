package repl

import (
	"context"
	"fmt"

	"magi/pkg/core"
)

// StatusCommand displays current evaluation status
type StatusCommand struct{}

// Execute shows current evaluation status
func (c *StatusCommand) Execute(ctx context.Context, session *REPLSession) error {
	session.mu.Lock()
	currentEval := session.currentEval
	session.mu.Unlock()

	if currentEval == nil {
		fmt.Fprint(session.output, "No evaluation running.\n")
		fmt.Fprint(session.output, "Hint: Use 'eval <topic>' to start an evaluation.\n")
		return nil
	}

	fmt.Fprintf(session.output, "\n=== Current Evaluation Status ===\n")
	fmt.Fprintf(session.output, "Topic: %s\n", currentEval.Topic)
	fmt.Fprintf(session.output, "Status: %s\n", currentEval.Status)
	fmt.Fprintf(session.output, "Rounds: %d\n", currentEval.DiscussionRounds)
	fmt.Fprintf(session.output, "Duration: %v\n", currentEval.TotalTime)

	if currentEval.ConsensusResult != nil {
		fmt.Fprintf(session.output, "\nConsensus: %s (%.0f%% confidence)\n",
			currentEval.ConsensusResult.Status,
			currentEval.ConsensusResult.Confidence*100)

		if len(currentEval.ConsensusResult.AgreementPoints) > 0 {
			fmt.Fprintf(session.output, "\nAgreement Points: %d\n", len(currentEval.ConsensusResult.AgreementPoints))
		}

		if len(currentEval.ConsensusResult.DivergentPoints) > 0 {
			fmt.Fprintf(session.output, "Divergent Points: %d\n", len(currentEval.ConsensusResult.DivergentPoints))
			for _, point := range currentEval.ConsensusResult.DivergentPoints {
				fmt.Fprintf(session.output, "  - %s\n", point)
			}
		}
	}

	if currentEval.Status == core.StatusDivergent {
		fmt.Fprintf(session.output, "\nHint: Use 'continue [context]' to resume evaluation.\n")
	}

	fmt.Fprintf(session.output, "\n")
	return nil
}

// Name returns the command name
func (c *StatusCommand) Name() string {
	return "status"
}

// Help returns usage information
func (c *StatusCommand) Help() string {
	return "status - Show current evaluation status"
}

// TimelineCommand displays observation timeline
type TimelineCommand struct {
	roundNumber int
}

// Execute shows observation timeline
func (c *TimelineCommand) Execute(ctx context.Context, session *REPLSession) error {
	session.mu.Lock()
	currentEval := session.currentEval
	session.mu.Unlock()

	if currentEval == nil {
		return fmt.Errorf("no evaluation found\nHint: Run 'eval <topic>' first")
	}

	if currentEval.Timeline == nil {
		fmt.Fprint(session.output, "No timeline available for this evaluation.\n")
		return nil
	}

	timeline := currentEval.Timeline

	fmt.Fprintf(session.output, "\n=== Observation Timeline ===\n")
	fmt.Fprintf(session.output, "Total Observations: %d\n", len(timeline.Observations))
	fmt.Fprintf(session.output, "Convergence: %.2f\n", timeline.ConvergenceMetrics.AgreementDelta)
	fmt.Fprintf(session.output, "\n")

	// Filter observations by round if specified
	if c.roundNumber > 0 {
		found := false
		for _, obs := range timeline.Observations {
			if obs.Round == c.roundNumber {
				displayObservation(session, obs)
				found = true
			}
		}
		if !found {
			fmt.Fprintf(session.output, "No observations found for round %d\n", c.roundNumber)
		}
	} else {
		// Show all observations grouped by round
		currentRound := -1
		for _, obs := range timeline.Observations {
			if obs.Round != currentRound {
				currentRound = obs.Round
				fmt.Fprintf(session.output, "--- Round %d ---\n", currentRound)
			}
			displayObservation(session, obs)
		}
	}

	fmt.Fprintf(session.output, "\n")
	return nil
}

// displayObservation formats and displays a single observation
func displayObservation(session *REPLSession, obs core.AgentObservation) {
	fmt.Fprintf(session.output, "[%s] %s: %s (confidence: %.2f)\n",
		obs.Timestamp.Format("15:04:05"),
		obs.AgentName,
		obs.Conclusion,
		obs.Confidence)
}

// Name returns the command name
func (c *TimelineCommand) Name() string {
	return "timeline"
}

// Help returns usage information
func (c *TimelineCommand) Help() string {
	return "timeline [round] - Show observation timeline"
}
