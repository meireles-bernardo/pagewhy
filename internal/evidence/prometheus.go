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

// Prometheus runs a fixed set of queries. A model never writes PromQL here, so
// the load on Prometheus stays predictable.
type Prometheus struct {
	BaseURL string
	Client  *http.Client
}

func (p Prometheus) Name() string { return "prometheus" }

func queries(a alert.Alert) []string {
	sel := fmt.Sprintf(`namespace=%q,pod=%q`, a.Namespace, a.Pod)
	return []string{
		fmt.Sprintf(`max_over_time(container_memory_working_set_bytes{%s,container!=""}[30m])`, sel),
		fmt.Sprintf(`kube_pod_container_resource_limits{%s,resource="memory"}`, sel),
		fmt.Sprintf(`increase(kube_pod_container_status_restarts_total{%s}[1h])`, sel),
	}
}

func (p Prometheus) Collect(ctx context.Context, a alert.Alert) ([]Item, error) {
	var items []Item
	var errs []error
	for _, q := range queries(a) {
		u := strings.TrimRight(p.BaseURL, "/") + "/api/v1/query?query=" + url.QueryEscape(q)
		body, err := get(ctx, p.Client, u, "")
		if err != nil {
			errs = append(errs, err)
			continue
		}
		s, err := describeVector(body)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if s != "" {
			items = append(items, Item{Source: "prometheus", Query: q, Content: s})
		}
	}
	return items, errors.Join(errs...)
}

func describeVector(raw []byte) (string, error) {
	var r struct {
		Status string `json:"status"`
		Error  string `json:"error"`
		Data   struct {
			Result []struct {
				Metric map[string]string `json:"metric"`
				Value  [2]any            `json:"value"` // [unix time, "value as text"]
			} `json:"result"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		return "", fmt.Errorf("decode prometheus result: %w", err)
	}
	if r.Status != "success" {
		return "", fmt.Errorf("prometheus: %s", r.Error)
	}
	var b strings.Builder
	for _, s := range r.Data.Result {
		fmt.Fprintf(&b, "container=%s value=%v\n", s.Metric["container"], s.Value[1])
	}
	return b.String(), nil
}
