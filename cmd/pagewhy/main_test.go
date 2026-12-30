package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const firing = `{"alerts":[{"status":"firing","labels":{"alertname":"KubePodCrashLooping","namespace":"shop","pod":"cart-1"}}]}`

func TestInvestigate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/namespaces/shop/pods/cart-1" {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(`{"status":{"containerStatuses":[{"name":"app","lastState":{"terminated":{"reason":"OOMKilled","exitCode":137}}}]}}`))
	}))
	defer srv.Close()

	var out strings.Builder
	if err := run(t.Context(), []string{"investigate", "-kube", srv.URL}, strings.NewReader(firing), &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"**Likely cause:** oom_killed", "E1 (cited)", "**Not collected:**"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("report has no %q:\n%s", want, out.String())
		}
	}
}

func TestInvestigateWithoutEvidenceFails(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	if err := run(t.Context(), []string{"investigate", "-kube", srv.URL}, strings.NewReader(firing), &strings.Builder{}); err == nil {
		t.Error("want an error when nothing could be read")
	}
}
