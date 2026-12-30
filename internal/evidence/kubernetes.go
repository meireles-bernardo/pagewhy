package evidence

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"pagewhy/internal/alert"
)

// Kubernetes reads a pod's status, its events and the log of its last crash.
type Kubernetes struct {
	BaseURL string // for example http://127.0.0.1:8001 from "kubectl proxy"
	Token   string
	Client  *http.Client
}

func (k Kubernetes) Name() string { return "kubernetes" }

type containerState struct {
	Waiting *struct {
		Reason  string `json:"reason"`
		Message string `json:"message"`
	} `json:"waiting"`
	Terminated *struct {
		Reason   string `json:"reason"`
		ExitCode int    `json:"exitCode"`
	} `json:"terminated"`
}

type pod struct {
	Spec struct {
		Containers []struct {
			Name      string `json:"name"`
			Image     string `json:"image"`
			Resources struct {
				Limits map[string]string `json:"limits"`
			} `json:"resources"`
		} `json:"containers"`
	} `json:"spec"`
	Status struct {
		Phase             string `json:"phase"`
		ContainerStatuses []struct {
			Name         string         `json:"name"`
			Ready        bool           `json:"ready"`
			RestartCount int            `json:"restartCount"`
			State        containerState `json:"state"`
			LastState    containerState `json:"lastState"`
		} `json:"containerStatuses"`
	} `json:"status"`
}

// Collect keeps what it managed to read even when one of the three calls fails.
func (k Kubernetes) Collect(ctx context.Context, a alert.Alert) ([]Item, error) {
	ns, name := url.PathEscape(a.Namespace), url.PathEscape(a.Pod)
	base := fmt.Sprintf("%s/api/v1/namespaces/%s", strings.TrimRight(k.BaseURL, "/"), ns)
	var items []Item
	var errs []error

	if body, err := get(ctx, k.Client, base+"/pods/"+name, k.Token); err != nil {
		errs = append(errs, err)
	} else if s, err := describePod(body); err != nil {
		errs = append(errs, err)
	} else {
		items = append(items, Item{Source: "kubernetes", Query: "pod status " + a.Pod, Content: s})
	}

	sel := url.QueryEscape("involvedObject.name=" + a.Pod)
	if body, err := get(ctx, k.Client, base+"/events?fieldSelector="+sel, k.Token); err != nil {
		errs = append(errs, err)
	} else if s, err := describeEvents(body); err != nil {
		errs = append(errs, err)
	} else if s != "" {
		items = append(items, Item{Source: "kubernetes", Query: "events for " + a.Pod, Content: s})
	}

	// The log of the previous container explains a crash. The current one is
	// often empty. A pod that never restarted has none, which is not an error.
	if body, err := get(ctx, k.Client, base+"/pods/"+name+"/log?previous=true&tailLines=50", k.Token); err == nil && len(body) > 0 {
		items = append(items, Item{Source: "kubernetes", Query: "previous log of " + a.Pod, Content: string(body)})
	}
	return items, errors.Join(errs...)
}

// describePod copies only the fields we name. Environment variables are left
// out on purpose: they often hold secrets.
func describePod(raw []byte) (string, error) {
	var p pod
	if err := json.Unmarshal(raw, &p); err != nil {
		return "", fmt.Errorf("decode pod: %w", err)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "phase=%s\n", p.Status.Phase)
	for _, c := range p.Spec.Containers {
		fmt.Fprintf(&b, "container=%s image=%s memory_limit=%s\n", c.Name, c.Image, c.Resources.Limits["memory"])
	}
	for _, s := range p.Status.ContainerStatuses {
		fmt.Fprintf(&b, "container=%s ready=%t restarts=%d", s.Name, s.Ready, s.RestartCount)
		if w := s.State.Waiting; w != nil {
			fmt.Fprintf(&b, " waiting=%s message=%q", w.Reason, w.Message)
		}
		if t := s.LastState.Terminated; t != nil {
			fmt.Fprintf(&b, " last_terminated=%s exit_code=%d", t.Reason, t.ExitCode)
		}
		b.WriteByte('\n')
	}
	return b.String(), nil
}

func describeEvents(raw []byte) (string, error) {
	var list struct {
		Items []struct {
			Type    string `json:"type"`
			Reason  string `json:"reason"`
			Message string `json:"message"`
			Count   int    `json:"count"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		return "", fmt.Errorf("decode events: %w", err)
	}
	var b strings.Builder
	for _, e := range list.Items {
		fmt.Fprintf(&b, "%s %s x%d: %s\n", e.Type, e.Reason, e.Count, e.Message)
	}
	return b.String(), nil
}
