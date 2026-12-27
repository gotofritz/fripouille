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

func TestOfFiles(t *testing.T) {
	files := func(kv ...string) map[string][]byte {
		m := map[string][]byte{}
		for i := 0; i < len(kv); i += 2 {
			m[kv[i]] = []byte(kv[i+1])
		}
		return m
	}
	base := fingerprint.OfFiles(files("go.mk", "a\nb\n", "go/x.sh", "c\n"))
	if !strings.HasPrefix(base, "sha256:") || len(base) != len("sha256:")+16 {
		t.Errorf("OfFiles() = %q", base)
	}
	if got := fingerprint.OfFiles(files("go/x.sh", "c\r\n", "go.mk", "a\r\nb\r\n")); got != base {
		t.Error("CRLF changed the fingerprint")
	}
	for name, other := range map[string]map[string][]byte{
		"helper changed": files("go.mk", "a\nb\n", "go/x.sh", "d\n"),
		"helper removed": files("go.mk", "a\nb\n"),
		"helper added":   files("go.mk", "a\nb\n", "go/x.sh", "c\n", "go/y.sh", ""),
		"helper renamed": files("go.mk", "a\nb\n", "go/y.sh", "c\n"),
		"content moved":  files("go.mk", "a\n", "go/x.sh", "b\nc\n"),
	} {
		if fingerprint.OfFiles(other) == base {
			t.Errorf("%s: same fingerprint", name)
		}
	}
}
