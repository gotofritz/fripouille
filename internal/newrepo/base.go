package newrepo

import (
	"cmp"
	"errors"
	"fmt"
	"go/version"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/stack"
	"github.com/gotofritz/fripouille/internal/strand"
)

// NoCode is the language of a repository without code.
const NoCode = "none"

// Languages are those a repository can be made in.
func Languages() []string {
	return []string{"go", "javascript", "python", "rust", "swift", "typescript", NoCode}
}

var (
	goodName = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)
	dotsToo  = regexp.MustCompile(`^[a-z][a-z0-9._-]*$`)
)

// CheckName says what is wrong with the name of a repository in language.
func CheckName(name, language string) error {
	if goodName.MatchString(name) || language == NoCode && dotsToo.MatchString(name) {
		return nil
	}
	return fmt.Errorf("%q cannot be a name: it starts with a lower-case letter and has only lower-case letters, digits, - and _ (and dots, when the language is none)", name)
}

// CheckLanguage says what is wrong with language.
func CheckLanguage(language string) error {
	if slices.Contains(Languages(), language) {
		return nil
	}
	return fmt.Errorf("%q is not a language frip can start: it has %s\nafter it come tags: %s", language, strings.Join(Languages(), ", "), strings.Join(stack.Tags(), ", "))
}

// CheckTags says what is wrong with tags for language.
func CheckTags(language string, tags []string) error {
	if language == NoCode && len(tags) > 0 {
		return errors.New("a repository without code has no tags")
	}
	for _, t := range tags {
		if !slices.Contains(stack.Tags(), t) {
			return fmt.Errorf("%q is not a tag: frip has %s\nthe languages are %s, and go first", t, strings.Join(stack.Tags(), ", "), strings.Join(Languages(), ", "))
		}
	}
	return nil
}

// manifest is the least that the tools of o.Language can do with, by file.
// stored says which units of the tooling strand the repository gets.
func manifest(o Options, h hub.Hub, stored func(unit string) bool) map[string]string {
	switch o.Language {
	case "go":
		module, goLine := o.Name, ""
		if owner := commonOwner(h); owner != "" {
			module = "github.com/" + owner + "/" + o.Name
		}
		if v := latestGo(h); v != "" {
			goLine = "\ngo " + v + "\n"
		}
		return map[string]string{"go.mod": "module " + module + "\n" + goLine}
	case "python":
		return map[string]string{"pyproject.toml": "[project]\nname = \"" + o.Name + "\"\nversion = \"0.1.0\"\n"}
	case "javascript":
		return map[string]string{"package.json": packageJSON(o.Name)}
	case "typescript":
		return map[string]string{"package.json": packageJSON(o.Name), tsconfig: firstTSConfig(o.Tags, stored)}
	case "rust":
		return map[string]string{"Cargo.toml": "[package]\nname = \"" + o.Name + "\"\nversion = \"0.1.0\"\nedition = \"2024\"\n"}
	case "swift":
		return map[string]string{"Package.swift": "// swift-tools-version: 6.0\nimport PackageDescription\n\nlet package = Package(name: \"" + o.Name + "\")\n"}
	default:
		return nil
	}
}

func packageJSON(name string) string {
	return "{\n  \"name\": \"" + name + "\",\n  \"private\": true,\n  \"type\": \"module\"\n}\n"
}

const tsconfig = "tsconfig.json"

// firstTSConfig is the file that the tooling strand starts for its units. It
// has to be there first: without one the code is JavaScript.
func firstTSConfig(tags []string, stored func(unit string) bool) string {
	units := []string{"typescript"}
	if slices.Contains(tags, "browser-extension") {
		units = append(units, "browser-extension")
	}
	units = slices.DeleteFunc(units, func(u string) bool { return !stored(u) })
	for _, s := range strand.All() {
		if w, ok := s.(strand.Wirer); ok && s.Name() == "tooling" {
			if text := w.Starters(units, func(string) string { return "" })[tsconfig]; text != "" {
				return text
			}
		}
	}
	return "{}\n"
}

// commonOwner is who owns most of the instances on GitHub, "" when none is there.
func commonOwner(h hub.Hub) string {
	count := map[string]int{}
	for _, in := range h.Instances {
		if owner, _, ok := strings.Cut(in.GitHub, "/"); ok {
			count[owner]++
		}
	}
	owners := slices.Sorted(maps.Keys(count))
	if len(owners) == 0 {
		return ""
	}
	return slices.MaxFunc(owners, func(a, b string) int { return cmp.Compare(count[a], count[b]) })
}

var goLine = regexp.MustCompile(`(?m)^go[ \t]+([0-9][^\s/]*)`)

// latestGo is the highest version in the top go.mod files of the instances, ""
// when there is none.
func latestGo(h hub.Hub) string {
	latest := ""
	for _, in := range h.Instances {
		data, err := os.ReadFile(filepath.Join(in.Path, "go.mod"))
		if err != nil {
			continue // not Go, or not here
		}
		if m := goLine.FindSubmatch(data); m != nil && version.Compare("go"+string(m[1]), "go"+latest) > 0 {
			latest = string(m[1])
		}
	}
	return latest
}
