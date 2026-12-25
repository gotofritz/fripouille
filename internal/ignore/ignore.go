// Package ignore matches slash-separated relative paths against
// gitignore-style patterns.
//
// Supported subset:
//
//   - blank lines and lines starting with # are skipped
//   - a leading ! negates a pattern; the last pattern that matches wins
//   - a trailing / matches directories only
//   - a / at the start or in the middle anchors the pattern to the root;
//     otherwise it matches at any level
//   - *, ? and [...] match within one path segment (path.Match); a pattern
//     path.Match rejects is compared literally
//   - ** as a whole segment matches any number of segments, including none
//   - a path whose parent directory is ignored is ignored too
//
// Anything else in gitignore (escapes, trailing-space rules) is not supported.
package ignore

import (
	"path"
	"strings"
)

// Matcher holds compiled patterns. The zero value matches nothing.
type Matcher struct {
	rules []rule
}

type rule struct {
	segments []string
	negate   bool
	dirOnly  bool
}

// New compiles patterns.
func New(patterns []string) *Matcher {
	m := &Matcher{}
	for _, p := range patterns {
		if r, ok := compile(p); ok {
			m.rules = append(m.rules, r)
		}
	}
	return m
}

func compile(p string) (rule, bool) {
	p = strings.TrimSpace(p)
	if p == "" || strings.HasPrefix(p, "#") {
		return rule{}, false
	}
	var r rule
	if strings.HasPrefix(p, "!") {
		r.negate = true
		p = p[1:]
	}
	if strings.HasSuffix(p, "/") {
		r.dirOnly = true
		p = strings.TrimRight(p, "/")
	}
	anchored := strings.Contains(p, "/")
	p = strings.TrimPrefix(p, "/")
	if p == "" {
		return rule{}, false
	}
	if !anchored {
		p = "**/" + p
	}
	r.segments = strings.Split(p, "/")
	return r, true
}

// MatchAbs reports whether an absolute path matches patterns written as
// absolute paths ("/home/me/x", or "C:/Users/me/x" on Windows).
func (m *Matcher) MatchAbs(abs string, isDir bool) bool {
	return m.Match(strings.TrimPrefix(strings.ReplaceAll(abs, `\`, "/"), "/"), isDir)
}

// Match reports whether rel (relative to the root) is ignored. isDir says
// whether rel is a directory.
func (m *Matcher) Match(rel string, isDir bool) bool {
	if m == nil || len(m.rules) == 0 {
		return false
	}
	segs := strings.Split(strings.ReplaceAll(rel, `\`, "/"), "/")
	for i := 1; i < len(segs); i++ {
		if m.matchOne(segs[:i], true) {
			return true
		}
	}
	return m.matchOne(segs, isDir)
}

func (m *Matcher) matchOne(segs []string, isDir bool) bool {
	ignored := false
	for _, r := range m.rules {
		if r.dirOnly && !isDir {
			continue
		}
		if matchSegments(r.segments, segs) {
			ignored = !r.negate
		}
	}
	return ignored
}

func matchSegments(pattern, segs []string) bool {
	if len(pattern) == 0 {
		return len(segs) == 0
	}
	if pattern[0] == "**" {
		for i := 0; i <= len(segs); i++ {
			if matchSegments(pattern[1:], segs[i:]) {
				return true
			}
		}
		return false
	}
	if len(segs) == 0 || !matchSegment(pattern[0], segs[0]) {
		return false
	}
	return matchSegments(pattern[1:], segs[1:])
}

func matchSegment(pattern, seg string) bool {
	ok, err := path.Match(pattern, seg)
	if err != nil {
		return pattern == seg
	}
	return ok
}
