package ignore_test

import (
	"testing"

	"github.com/gotofritz/fripouille/internal/ignore"
)

func TestMatch(t *testing.T) {
	tests := []struct {
		name     string
		patterns []string
		path     string
		isDir    bool
		want     bool
	}{
		{name: "no patterns", patterns: nil, path: "a", isDir: true, want: false},
		{name: "comment and blank lines ignored", patterns: []string{"# archive", "", "   "}, path: "archive", isDir: true, want: false},
		{name: "plain name at top level", patterns: []string{"archive"}, path: "archive", isDir: true, want: true},
		{name: "plain name at any level", patterns: []string{"archive"}, path: "clientA/archive", isDir: true, want: true},
		{name: "plain name matches files too", patterns: []string{"notes.txt"}, path: "a/notes.txt", want: true},
		{name: "trailing slash only matches dirs", patterns: []string{"archive/"}, path: "archive", isDir: false, want: false},
		{name: "trailing slash matches dir", patterns: []string{"archive/"}, path: "archive", isDir: true, want: true},
		{name: "leading slash anchors", patterns: []string{"/archive"}, path: "x/archive", isDir: true, want: false},
		{name: "leading slash matches at root", patterns: []string{"/archive"}, path: "archive", isDir: true, want: true},
		{name: "inner slash anchors", patterns: []string{"clientA/old"}, path: "clientA/old", isDir: true, want: true},
		{name: "inner slash does not float", patterns: []string{"clientA/old"}, path: "x/clientA/old", isDir: true, want: false},
		{name: "star within a segment", patterns: []string{"tmp-*"}, path: "a/tmp-1", isDir: true, want: true},
		{name: "star does not cross slash", patterns: []string{"/a*/c"}, path: "ab/x/c", isDir: true, want: false},
		{name: "question mark", patterns: []string{"v?"}, path: "v1", isDir: true, want: true},
		{name: "character class", patterns: []string{"v[0-9]"}, path: "v7", isDir: true, want: true},
		{name: "double star prefix", patterns: []string{"**/node_modules"}, path: "a/b/node_modules", isDir: true, want: true},
		{name: "double star prefix at root", patterns: []string{"**/node_modules"}, path: "node_modules", isDir: true, want: true},
		{name: "double star middle", patterns: []string{"a/**/z"}, path: "a/b/c/z", isDir: true, want: true},
		{name: "double star middle zero segments", patterns: []string{"a/**/z"}, path: "a/z", isDir: true, want: true},
		{name: "double star suffix", patterns: []string{"a/**"}, path: "a/b/c", isDir: false, want: true},
		{name: "negation re-includes", patterns: []string{"tmp-*", "!tmp-keep"}, path: "tmp-keep", isDir: true, want: false},
		{name: "last match wins", patterns: []string{"!tmp-keep", "tmp-*"}, path: "tmp-keep", isDir: true, want: true},
		{name: "ignored parent ignores child", patterns: []string{"archive/"}, path: "archive/old/repo", isDir: true, want: true},
		{name: "bad pattern is matched literally", patterns: []string{"a["}, path: "a[", isDir: true, want: true},
		{name: "backslash path separators are normalised", patterns: []string{"/a/b"}, path: `a\b`, isDir: true, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := ignore.New(tt.patterns)
			if got := m.Match(tt.path, tt.isDir); got != tt.want {
				t.Errorf("Match(%q, dir=%v) with %q = %v, want %v", tt.path, tt.isDir, tt.patterns, got, tt.want)
			}
		})
	}
}

func TestMatchAbs(t *testing.T) {
	m := ignore.New([]string{"/home/me/work/archive", "/home/me/work/clientA/*/old", "C:/Users/me/scratch"})
	tests := []struct {
		path string
		want bool
	}{
		{"/home/me/work/archive", true},
		{"/home/me/work/archive/old/x", true},
		{"/home/me/work/clientA/p2/old", true},
		{"/home/me/work/clientA/p2/new", false},
		{"/home/me/other/archive", false},
		{`C:\Users\me\scratch\a`, true},
	}
	for _, tt := range tests {
		if got := m.MatchAbs(tt.path, true); got != tt.want {
			t.Errorf("MatchAbs(%q) = %v, want %v", tt.path, got, tt.want)
		}
	}
	var nilM *ignore.Matcher
	if nilM.MatchAbs("/x", true) {
		t.Error("nil matcher matched")
	}
}
