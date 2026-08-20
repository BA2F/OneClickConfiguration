package state

import (
	"strings"
	"testing"
)

func TestRedactSecrets(t *testing.T) {
	input := "Authorization: Bearer abc123\napi_key=secret\nhttps://user:password@example.com/path"
	got := redact(input)
	for _, secret := range []string{"abc123", "secret", "password"} {
		if strings.Contains(got, secret) {
			t.Fatalf("secret %q remains in %q", secret, got)
		}
	}
	if strings.Count(got, "[REDACTED]") != 3 {
		t.Fatalf("unexpected redaction: %q", got)
	}
}
