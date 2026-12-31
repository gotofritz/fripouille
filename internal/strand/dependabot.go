package strand

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

const (
	dependabotFile      = ".github/dependabot.yml"
	otherDependabotFile = ".github/dependabot.yaml"
	preCommitFile       = ".pre-commit-config.yaml"
)

// Repository is what a computed block depends on.
type Repository struct {
	// Files are all of the repository's, and Components the folders of its
	// components, both slash separated.
	Files, Components []string
	// Read is a file's text, "" when it is not there.
	Read func(file string) string
	// Received reports whether it has the unit called key from another
	// repository, and Started whether that unit started in it.
	Received, Started func(key string) bool
}

// updates is an entry of Dependabot's settings: an ecosystem in a folder.
type updates struct {
	ecosystem, directory string
	prefix               string
	// exclude are the files, and ignore the dependencies, to leave alone.
	exclude, ignore []string
}

func (u updates) String() string { return u.ecosystem + " in " + u.directory }

func (u updates) text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "- package-ecosystem: %s\n  directory: %s\n  schedule:\n    interval: weekly\n", u.ecosystem, u.directory)
	fmt.Fprintf(&b, "  commit-message:\n    prefix: %s\n    include: scope\n  groups:\n    %s-minor-patch:\n      update-types: [minor, patch]\n", u.prefix, u.ecosystem)
	if len(u.exclude) > 0 {
		b.WriteString("  exclude-paths:\n")
	}
	for _, f := range u.exclude {
		fmt.Fprintf(&b, "    - %s\n", f)
	}
	if len(u.ignore) > 0 {
		b.WriteString("  ignore:\n")
	}
	for _, d := range u.ignore {
		fmt.Fprintf(&b, "    - dependency-name: %s\n", d)
	}
	return b.String()
}

// manifests are the files that Dependabot needs in a component's folder, by
// ecosystem.
func manifests() map[string]string {
	return map[string]string{"cargo": "Cargo.toml", "gomod": "go.mod", "npm": "package.json", "swift": "Package.swift", "uv": "uv.lock"}
}

// allUpdates are the entries a repository should have, sorted. It has none
// that finds nothing to update, which Dependabot takes for an error.
func allUpdates(r Repository) []updates {
	var out []updates
	for _, comp := range r.Components {
		for ecosystem, file := range manifests() {
			if contains(r.Files, path.Join(comp, file)) {
				out = append(out, updates{ecosystem: ecosystem, directory: path.Join("/", comp), prefix: "chore"})
			}
		}
	}
	shared := receivedWorkflows(r)
	if slices.ContainsFunc(r.Files, func(f string) bool { return IsWorkflow(f) && !contains(shared, f) }) {
		out = append(out, updates{ecosystem: "github-actions", directory: "/", prefix: "ci", exclude: shared})
	}
	if own, received := hookRepositories(r); len(own) > 0 {
		out = append(out, updates{ecosystem: "pre-commit", directory: "/", prefix: "chore", ignore: received})
	}
	terraform := func(f string) bool { return path.Dir(f) == "infra" && path.Ext(f) == ".tf" }
	if r.Started("github/settings") && slices.ContainsFunc(r.Files, terraform) {
		out = append(out, updates{ecosystem: "terraform", directory: "/infra", prefix: "chore"})
	}
	slices.SortFunc(out, func(a, b updates) int { return strings.Compare(a.String(), b.String()) })
	return out
}

// receivedWorkflows are the workflows that came from other repositories.
func receivedWorkflows(r Repository) []string {
	var out []string
	s := githubStrand{}
	for _, u := range s.Units(r.Files, nil) {
		if !r.Received(UnitKey(s, u.Name)) {
			continue
		}
		for _, f := range u.Files {
			if IsWorkflow(f) {
				out = append(out, f)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// hookRepositories are the addresses of the repositories that pre-commit takes
// hooks from: those to update here, and those in a block from elsewhere.
func hookRepositories(r Repository) (own, received []string) {
	content := r.Read(preCommitFile)
	inside, outside := "", content
	key := UnitKey(toolingStrand{}, "pre-commit")
	if b, there, err := findBlock(content, key); err == nil && there && r.Received(key) {
		inside, outside = content[b.start:b.end], content[:b.start]+content[b.end:]
	}
	received = hookAddresses(inside)
	own = slices.DeleteFunc(hookAddresses(outside), func(a string) bool { return contains(received, a) })
	return own, received
}

func hookAddresses(text string) []string {
	var out []string
	address := regexp.MustCompile(`^\s*(?:-\s+)?repo:\s*["']?(https?://[^\s"'#]+)`)
	for _, line := range normalise(text) {
		if m := address.FindStringSubmatch(line); m != nil && !contains(out, m[1]) {
			out = append(out, m[1])
		}
	}
	return out
}

// ownUpdates are the entries outside the block. One whose folder is not clear
// has none.
func ownUpdates(content string) []updates {
	if b, there, err := findBlock(content, UnitKey(toolingStrand{}, "dependabot")); err == nil && there {
		content = content[:b.start] + content[b.end:]
	}
	key := regexp.MustCompile(`^\s*(?:-\s+)?(package-ecosystem|directory):\s*["']?([^\s"'#]+)`)
	var out []updates
	item := -1 // the indentation of the list's items
	for _, line := range normalise(content) {
		if in := len(indentOf(line)); strings.HasPrefix(strings.TrimSpace(line), "- ") && (item < 0 || in <= item) {
			item = in
			out = append(out, updates{})
		}
		m := key.FindStringSubmatch(line)
		switch {
		case m == nil || len(out) == 0:
		case m[1] == "directory":
			out[len(out)-1].directory = path.Join("/", m[2])
		default:
			out[len(out)-1].ecosystem = m[2]
		}
	}
	return slices.DeleteFunc(out, func(u updates) bool { return u.ecosystem == "" })
}

// own reports whether the repository has an entry of its own in place of u.
func (u updates) own(own []updates) bool {
	return slices.ContainsFunc(own, func(o updates) bool {
		return o.ecosystem == u.ecosystem && (o.directory == u.directory || o.directory == "")
	})
}

// OwnUpdates are the entries that a repository wrote itself and that the block
// would have without them.
func OwnUpdates(r Repository) []string {
	own := ownUpdates(r.Read(dependabotFile))
	var out []string
	for _, u := range allUpdates(r) {
		if u.own(own) {
			out = append(out, u.String())
		}
	}
	return out
}

// dependabotText is what the block of tooling/dependabot holds.
func dependabotText(r Repository) string {
	if contains(r.Files, otherDependabotFile) {
		return "" // Dependabot reads one file
	}
	content := r.Read(dependabotFile)
	own := ownUpdates(content)
	text := ""
	for _, u := range allUpdates(r) {
		if !u.own(own) {
			text += u.text()
		}
	}
	if _, there, err := findBlock(content, UnitKey(toolingStrand{}, "dependabot")); text == "" && len(own) == 0 && there && err == nil {
		return "[]\n" // the list may not be without a value
	}
	return text
}
