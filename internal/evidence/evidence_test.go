package evidence

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"pagewhy/internal/alert"
)

var cart = alert.Alert{Name: "A", Namespace: "shop", Pod: "cart-1"}

type fake struct {
	name  string
	items []Item
	err   error
	hang  bool
}

func (f fake) Name() string { return f.name }
func (f fake) Collect(ctx context.Context, _ alert.Alert) ([]Item, error) {
	if f.hang {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return f.items, f.err
}

func TestCollectAllKeepsPartialEvidence(t *testing.T) {
	items, errs := CollectAll(t.Context(), cart, []Collector{
		fake{name: "ok", items: []Item{{Content: "password=hunter2"}}},
		fake{name: "broken", err: errors.New("boom")},
		fake{name: "slow", hang: true},
		fake{name: "ok2", items: []Item{{Content: "fine"}}},
	}, 20*time.Millisecond)

	if len(items) != 2 || items[0].ID != "E1" || items[1].ID != "E2" {
		t.Fatalf("got items %+v", items)
	}
	if strings.Contains(items[0].Content, "hunter2") {
		t.Error("content was not redacted")
	}
	if len(errs) != 2 || !errors.Is(errs[1], context.DeadlineExceeded) {
		t.Errorf("got errors %v", errs)
	}
}

func TestKubernetes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("collector sent %s", r.Method)
		}
		switch {
		case strings.HasSuffix(r.URL.Path, "/log"):
			w.Write([]byte("fatal: out of memory\n"))
		case strings.HasSuffix(r.URL.Path, "/events"):
			w.WriteHeader(http.StatusForbidden)
		default:
			w.Write([]byte(`{"spec":{"containers":[{"name":"app","image":"cart:1","env":[{"name":"KEY","value":"do-not-read"}],
				"resources":{"limits":{"memory":"256Mi"}}}]},
				"status":{"phase":"Running","containerStatuses":[{"name":"app","restartCount":9,
				"lastState":{"terminated":{"reason":"OOMKilled","exitCode":137}}}]}}`))
		}
	}))
	defer srv.Close()

	items, err := Kubernetes{BaseURL: srv.URL, Client: srv.Client()}.Collect(t.Context(), cart)
	if err == nil || !strings.Contains(err.Error(), "403") {
		t.Errorf("the forbidden call must be reported, got %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("want pod and log despite the failure, got %+v", items)
	}
	if !strings.Contains(items[0].Content, "last_terminated=OOMKilled exit_code=137") {
		t.Errorf("status lost: %s", items[0].Content)
	}
	if strings.Contains(items[0].Content, "do-not-read") {
		t.Error("environment variables must never be collected")
	}
}

func TestPrometheusAndLoki(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/loki") {
			w.Write([]byte(`{"data":{"result":[{"values":[["2","error two"],["1","error one"]]}]}}`))
			return
		}
		w.Write([]byte(`{"status":"success","data":{"result":[{"metric":{"container":"app"},"value":[1,"42"]}]}}`))
	}))
	defer srv.Close()

	got, err := Prometheus{BaseURL: srv.URL, Client: srv.Client()}.Collect(t.Context(), cart)
	if err != nil || len(got) != 3 || got[0].Content != "container=app value=42\n" {
		t.Errorf("prometheus: %+v, %v", got, err)
	}
	got, err = Loki{BaseURL: srv.URL, Client: srv.Client()}.Collect(t.Context(), cart)
	if err != nil || len(got) != 1 || got[0].Content != "error two\nerror one" {
		t.Errorf("loki: %+v, %v", got, err)
	}
}
