package diagnose

import (
	"context"
	"strings"

	"pagewhy/internal/alert"
	"pagewhy/internal/evidence"
)

// Rules is the baseline: free, instant and predictable. The model has to beat it
// to be worth its cost.
type Rules struct{}

func (Rules) Name() string { return "rules" }

// The order matters: the first rule that matches wins, so the most specific
// signals come first.
var rules = []struct {
	cause Cause
	any   []string
	next  string
}{
	{OOMKilled, []string{"last_terminated=OOMKilled"}, "Compare the memory limit with real use, then check for a leak before raising it."},
	{BadImage, []string{"waiting=ImagePullBackOff", "waiting=ErrImagePull"}, "Check the image tag and the pull credentials."},
	{Unschedulable, []string{"FailedScheduling"}, "Compare the pod's requests, taints and affinity with the free nodes."},
	{DependencyDown, []string{"connection refused", "no such host"}, "Check the service that the pod calls."},
	{FailingProbe, []string{"Liveness probe failed", "Readiness probe failed"}, "Compare the probe's timeout with the real response time."},
	{BadConfig, []string{"CreateContainerConfigError", "missing required", "invalid configuration"}, "Compare the ConfigMap and Secret with the last working release."},
}

func (Rules) Diagnose(_ context.Context, _ alert.Alert, items []evidence.Item) (Diagnosis, error) {
	for _, r := range rules {
		for _, it := range items {
			for _, needle := range r.any {
				if strings.Contains(it.Content, needle) {
					return Diagnosis{
						Cause:       r.cause,
						Explanation: "Found \"" + needle + "\" in " + it.Query + ".",
						Evidence:    []string{it.ID},
						NextStep:    r.next,
					}, nil
				}
			}
		}
	}
	return Diagnosis{Cause: Unknown, Explanation: "No rule matched.", NextStep: "Read the evidence below by hand."}, nil
}
