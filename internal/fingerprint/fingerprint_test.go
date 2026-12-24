package fingerprint_test

import (
	"strings"
	"testing"

	"github.com/gotofritz/fripouille/internal/fingerprint"
)

func TestOf(t *testing.T) {
	a := fingerprint.Of([]byte("test:\n\tgo test\n"))
	if !strings.HasPrefix(a, "sha256:") || len(a) != len("sha256:")+16 {
		t.Errorf("Of() = %q, want sha256: and 16 hex characters", a)
	}
	if b := fingerprint.Of([]byte("test:\n\tgo test\n")); a != b {
		t.Errorf("same content: %q != %q", a, b)
	}
	if c := fingerprint.Of([]byte("test:\n\tgo test -race\n")); a == c {
		t.Error("different content gave the same fingerprint")
	}
	if d := fingerprint.Of([]byte("test:\r\n\tgo test\r\n")); a != d {
		t.Errorf("CRLF changed the fingerprint: %q != %q", a, d)
	}
	if e := fingerprint.Of([]byte("a\rb")); e == fingerprint.Of([]byte("a\nb")) {
		t.Error("a lone CR was treated as a line ending")
	}
}
