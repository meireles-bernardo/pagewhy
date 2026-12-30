package redact

import (
	"strings"
	"testing"
)

func TestSecrets(t *testing.T) {
	for name, tc := range map[string]struct{ in, secret, keep string }{
		"password in a URL": {"dial postgres://app:hunter2@db:5432/shop", "hunter2", "db:5432/shop"},
		"key and value":     {"DB_PASSWORD=hunter2 retry=3", "hunter2", "retry=3"},
		"JSON":              {`{"api_key": "abc123", "user": "bo"}`, "abc123", `"user": "bo"`},
		"bearer header":     {"Authorization: Bearer abc.def-123", "abc.def-123", "Authorization"},
		"AWS key":           {"using AKIAABCDEFGHIJKLMNOP now", "AKIAABCDEFGHIJKLMNOP", "now"},
		"JWT":               {"got eyJhbGci.eyJzdWIi.c2ln from client", "eyJzdWIi", "from client"},
	} {
		t.Run(name, func(t *testing.T) {
			got := Secrets(tc.in)
			if strings.Contains(got, tc.secret) {
				t.Errorf("secret survived: %s", got)
			}
			if !strings.Contains(got, tc.keep) {
				t.Errorf("removed too much: %s", got)
			}
		})
	}
	const plain = "connect postgres.shop.svc:5432: connection refused"
	if got := Secrets(plain); got != plain {
		t.Errorf("changed a harmless line: %s", got)
	}
}
