// Package diagnose turns evidence into a cause, and refuses unsupported claims.
package diagnose

import (
	"context"
	"fmt"
	"slices"

	"pagewhy/internal/alert"
	"pagewhy/internal/evidence"
)

// Cause is a closed list. A fixed set can be measured; free text cannot.
type Cause string

const (
	OOMKilled      Cause = "oom_killed"
	BadImage       Cause = "bad_image"
	BadConfig      Cause = "bad_config"
	Unschedulable  Cause = "unschedulable"
	FailingProbe   Cause = "failing_probe"
	DependencyDown Cause = "dependency_down"
	Unknown        Cause = "unknown"
)

// Causes lists every valid answer.
var Causes = []Cause{OOMKilled, BadImage, BadConfig, Unschedulable, FailingProbe, DependencyDown, Unknown}

// Diagnosis is an answer together with the evidence that supports it.
type Diagnosis struct {
	Cause       Cause    `json:"cause"`
	Explanation string   `json:"explanation"`
	Evidence    []string `json:"evidence"`
	NextStep    string   `json:"next_step"`
}

// Diagnoser is implemented by the rules and by the model, so that both can be
// measured on the same scenarios.
type Diagnoser interface {
	Name() string
	Diagnose(ctx context.Context, a alert.Alert, items []evidence.Item) (Diagnosis, error)
}

// Check downgrades an answer that does not hold up: a cause outside the list, a
// citation of evidence that does not exist, or a cause with no citation at all.
// The prompt asks for this too, but a prompt is a request and this is a guarantee.
func Check(d Diagnosis, items []evidence.Item) Diagnosis {
	reject := func(why string) Diagnosis {
		return Diagnosis{
			Cause:       Unknown,
			Explanation: "Answer rejected: " + why + ".",
			NextStep:    "Read the evidence below by hand.",
		}
	}
	if !slices.Contains(Causes, d.Cause) {
		return reject(fmt.Sprintf("cause %q is not in the list", d.Cause))
	}
	for _, id := range d.Evidence {
		if !slices.ContainsFunc(items, func(i evidence.Item) bool { return i.ID == id }) {
			return reject(fmt.Sprintf("it cites %s, which does not exist", id))
		}
	}
	if d.Cause != Unknown && len(d.Evidence) == 0 {
		return reject("it cites no evidence")
	}
	return d
}
