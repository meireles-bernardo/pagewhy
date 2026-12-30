package alert

import (
	"errors"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	const firing = `{"alerts":[
		{"status":"resolved","labels":{"alertname":"Old","namespace":"a","pod":"b"}},
		{"status":"firing","labels":{"alertname":"New","namespace":"shop","pod":"cart-1"},"annotations":{"summary":"s"}}]}`
	got, err := Parse(strings.NewReader(firing))
	if err != nil {
		t.Fatal(err)
	}
	if want := (Alert{"New", "shop", "cart-1", "s"}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}

	if _, err := Parse(strings.NewReader(`{"alerts":[]}`)); !errors.Is(err, ErrNoFiringAlert) {
		t.Errorf("empty payload: got %v", err)
	}
	if _, err := Parse(strings.NewReader(`{"alerts":[{"status":"firing","labels":{"alertname":"NodeDown"}}]}`)); err == nil {
		t.Error("an alert without a pod must be refused")
	}
	if _, err := Parse(strings.NewReader(`not json`)); err == nil {
		t.Error("bad JSON must be refused")
	}
}
