// Package alert reads the webhook payload that Alertmanager sends.
package alert

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// Alert is the part of an Alertmanager alert that an investigation needs.
type Alert struct {
	Name      string
	Namespace string
	Pod       string
	Summary   string
}

type payload struct {
	Alerts []struct {
		Status      string            `json:"status"`
		Labels      map[string]string `json:"labels"`
		Annotations map[string]string `json:"annotations"`
	} `json:"alerts"`
}

const maxPayload = 1 << 20 // 1 MiB, far above a real alert.

// ErrNoFiringAlert means the payload held only resolved alerts, or none.
var ErrNoFiringAlert = errors.New("no firing alert in payload")

// Parse returns the first firing alert. A namespace and a pod are required,
// because every query is scoped to them.
func Parse(r io.Reader) (Alert, error) {
	var p payload
	if err := json.NewDecoder(io.LimitReader(r, maxPayload)).Decode(&p); err != nil {
		return Alert{}, fmt.Errorf("decode alertmanager payload: %w", err)
	}
	for _, a := range p.Alerts {
		if a.Status != "firing" {
			continue
		}
		out := Alert{
			Name:      a.Labels["alertname"],
			Namespace: a.Labels["namespace"],
			Pod:       a.Labels["pod"],
			Summary:   a.Annotations["summary"],
		}
		if out.Namespace == "" || out.Pod == "" {
			return Alert{}, fmt.Errorf("alert %q has no namespace or pod label", out.Name)
		}
		return out, nil
	}
	return Alert{}, ErrNoFiringAlert
}
