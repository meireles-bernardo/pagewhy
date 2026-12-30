// Package eval measures a diagnoser on recorded incidents.
package eval

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"pagewhy/internal/alert"
	"pagewhy/internal/diagnose"
	"pagewhy/internal/evidence"
)

// Scenario is one incident with its evidence and the right answer.
type Scenario struct {
	Name  string          `json:"-"`
	Why   string          `json:"why"`
	Alert alert.Alert     `json:"alert"`
	Items []evidence.Item `json:"evidence"`
	Want  diagnose.Cause  `json:"want"`
}

// Outcome separates the two ways to fail. A wrong cause sends the engineer the
// wrong way; "unknown" only wastes the call.
type Outcome string

const (
	Correct Outcome = "correct"
	Missed  Outcome = "missed" // said unknown when there was an answer
	Wrong   Outcome = "WRONG"
)

type Result struct {
	Scenario Scenario
	Got      diagnose.Diagnosis
	Outcome  Outcome
}

func Load(dir string) ([]Scenario, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no scenarios in %s", dir)
	}
	var out []Scenario
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		var s Scenario
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		s.Name = filepath.Base(f[:len(f)-len(".json")])
		out = append(out, s)
	}
	return out, nil
}

func Run(ctx context.Context, d diagnose.Diagnoser, scenarios []Scenario) ([]Result, error) {
	var out []Result
	for _, s := range scenarios {
		got, err := d.Diagnose(ctx, s.Alert, s.Items)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", s.Name, err)
		}
		got = diagnose.Check(got, s.Items)
		o := Wrong
		switch got.Cause {
		case s.Want:
			o = Correct
		case diagnose.Unknown:
			o = Missed
		}
		out = append(out, Result{s, got, o})
	}
	return out, nil
}
