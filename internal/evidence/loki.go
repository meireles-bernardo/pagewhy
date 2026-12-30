package evidence

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"pagewhy/internal/alert"
)

// Loki reads the latest log lines that look like problems.
type Loki struct {
	BaseURL string
	Client  *http.Client
	Now     func() time.Time // replaced in tests
}

func (l Loki) Name() string { return "loki" }

func (l Loki) Collect(ctx context.Context, a alert.Alert) ([]Item, error) {
	q := fmt.Sprintf(`{namespace=%q,pod=%q} |~ "(?i)(error|fatal|panic|refused|timeout|denied)"`, a.Namespace, a.Pod)
	now := time.Now
	if l.Now != nil {
		now = l.Now
	}
	v := url.Values{
		"query":     {q},
		"limit":     {"50"},
		"direction": {"backward"},
		"start":     {fmt.Sprint(now().Add(-30 * time.Minute).UnixNano())},
		"end":       {fmt.Sprint(now().UnixNano())},
	}
	body, err := get(ctx, l.Client, strings.TrimRight(l.BaseURL, "/")+"/loki/api/v1/query_range?"+v.Encode(), "")
	if err != nil {
		return nil, err
	}
	var r struct {
		Data struct {
			Result []struct {
				Values [][2]string `json:"values"` // [nanoseconds, line]
			} `json:"result"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, fmt.Errorf("decode loki result: %w", err)
	}
	var lines []string
	for _, s := range r.Data.Result {
		for _, val := range s.Values {
			lines = append(lines, val[1])
		}
	}
	if len(lines) == 0 {
		return nil, nil
	}
	return []Item{{Source: "loki", Query: q, Content: strings.Join(lines, "\n")}}, nil
}
