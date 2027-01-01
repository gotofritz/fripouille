package strand

import (
	"path"
	"regexp"
	"slices"
	"strings"
)

// docsStrand is the docs strand: the documents for people who use a repository
// or want to change it. It looks for text in them, and judges none.
type docsStrand struct{}

const (
	readmeFile       = "README.md"
	contributingFile = "CONTRIBUTING.md"
	licenseFile      = "LICENSE"
	changelogFile    = "CHANGELOG.md"
	userGuide        = "docs/user-guide.md"
	developerGuide   = "docs/developer-guide.md"

	// releasesPage is GitHub's page, from a README in the top folder.
	releasesPage = "../../releases"

	// unwritten starts the line that a first version has until someone has
	// written the document.
	unwritten     = "<!-- frip: still to be written."
	unwrittenLine = unwritten + " Delete this line once it is. -->\n"
)

// licenseName matches the names a licence can have, such as LICENSE-MIT.
var licenseName = regexp.MustCompile(`(?i)^(licen[cs]e|copying|unlicense)(-[\w.-]+?)?(\.(md|markdown|txt|rst|adoc))?$`)

// document is one that a repository writes itself.
type document struct {
	name string
	// file is "" for one that is only a line in the README.
	file string
	// code is true when only a repository with code needs it.
	code bool
}

func documents() []document {
	return []document{
		{name: "readme", file: readmeFile},
		{name: "user-guide", file: userGuide, code: true},
		{name: "developer-guide", file: developerGuide, code: true},
		{name: "changelog", code: true},
		{name: "screenshot", code: true},
	}
}

func (docsStrand) Name() string { return "docs" }

func (docsStrand) Includes(rel string) bool {
	return licenseName.MatchString(rel) || contains([]string{readmeFile, contributingFile, changelogFile, userGuide, developerGuide}, rel)
}

func (docsStrand) RepositoryWide() bool { return true }

func (docsStrand) UnitNames([]string) []string { return []string{"contributing", "license"} }

func (docsStrand) Main(name string) string {
	return map[string]string{"contributing": contributingFile, "license": licenseFile}[name]
}

func (docsStrand) KeepsOwn(name string) bool { return name == "license" }

func (d docsStrand) NotUnit(name string, languages []string) string {
	return notUnit(d.Name(), name, d.UnitNames(languages))
}

func (d docsStrand) Units(files, languages []string) []Unit {
	var out []Unit
	for _, name := range d.UnitNames(languages) {
		if f := d.Main(name); contains(files, f) {
			out = append(out, Unit{Name: name, Main: f, Files: []string{f}, Scope: []string{f}})
		}
	}
	return out
}

// Expected leaves the licence out of a repository that has one, whatever its
// name and terms.
func (d docsStrand) Expected(p Place) []string {
	names := d.UnitNames(p.Languages)
	if licenseAmong(p.Files) != "" {
		names = slices.DeleteFunc(names, d.KeepsOwn)
	}
	return names
}

func licenseAmong(files []string) string {
	if i := slices.IndexFunc(files, licenseName.MatchString); i >= 0 {
		return files[i]
	}
	return ""
}

func (docsStrand) CanRequire(item string) bool {
	return slices.ContainsFunc(documents(), func(d document) bool { return d.name == item })
}

func (docsStrand) Required(languages []string) []string {
	code := slices.ContainsFunc(languages, func(l string) bool { return l != "terraform" })
	var names []string
	for _, d := range documents() {
		if code || !d.code {
			names = append(names, d.name)
		}
	}
	slices.Sort(names)
	return names
}

// needed are the documents that p should have and does not do without.
func (d docsStrand) needed(p Place) []document {
	required := d.Required(p.Languages)
	return slices.DeleteFunc(documents(), func(doc document) bool {
		return !contains(required, doc.name) || contains(p.NotNeeded, UnitKey(d, doc.name))
	})
}

func (d docsStrand) Documents(p Place, read func(file string) string) Documents {
	var out Documents
	hasReadme := contains(p.Files, readmeFile)
	readme := comments.ReplaceAllString(read(readmeFile), "")
	links := targets(linkTarget, readme)
	needed := d.needed(p)
	for _, doc := range documents() {
		lacks := false
		switch {
		case doc.file != "":
			lacks = !contains(p.Files, doc.file)
		case !hasReadme:
			continue // one issue is enough
		case doc.name == "changelog":
			lacks = !slices.ContainsFunc(links, isChangelog)
		case doc.name == "screenshot":
			lacks = !slices.ContainsFunc(targets(imageTarget, readme), func(t string) bool { return contains(p.Files, t) })
		}
		switch {
		case lacks && slices.Contains(needed, doc):
			out.Missing = append(out.Missing, doc.name)
		case !lacks && contains(p.NotNeeded, UnitKey(d, doc.name)):
			out.NeedLess = append(out.NeedLess, doc.name)
		}
	}
	slices.Sort(out.Missing)
	for _, f := range []string{readmeFile, developerGuide, userGuide} {
		if contains(p.Files, f) && isUnwritten(read(f)) {
			out.Unwritten = append(out.Unwritten, f)
		}
	}
	if !hasReadme {
		return out
	}
	linked := func(file string) bool {
		return slices.ContainsFunc(links, func(t string) bool {
			return t == file || strings.Contains(t, "://") && strings.Contains(t, "/blob/") && strings.HasSuffix(t, "/"+file)
		})
	}
	for _, l := range docLinks(p.Files) {
		switch {
		case l.changelog && contains(out.Missing, "changelog"):
			out.Links += l.line
		case !l.changelog && !linked(l.file):
			out.Links += l.line
			out.Unlinked = append(out.Unlinked, l.file)
		}
	}
	slices.Sort(out.Unlinked)
	return out
}

// docLink is a line of the README's list of documents.
type docLink struct {
	file, line string
	changelog  bool
}

// docLinks are the lines for the documents among files, and for the changelog.
func docLinks(files []string) []docLink {
	line := func(text, file, about string) docLink {
		return docLink{file: file, line: "- [" + text + "](" + file + ")" + about + "\n"}
	}
	changelog := line("Changelog", releasesPage, ": what changed in each release")
	if contains(files, changelogFile) {
		changelog = line("Changelog", changelogFile, ": what changed in each release")
	}
	changelog.changelog = true
	all := []docLink{
		line("User guide", userGuide, ": how to install and use it"),
		line("Developer guide", developerGuide, ": how to set it up, and how it is built"),
		line("Contributing", contributingFile, ": how to report a problem or send a change"),
		changelog,
	}
	if l := licenseAmong(files); l != "" {
		all = append(all, line("License", l, ""))
	}
	return slices.DeleteFunc(all, func(l docLink) bool { return !l.changelog && !contains(files, l.file) })
}

var (
	comments = regexp.MustCompile(`(?s)<!--.*?-->`)
	// linkTarget is where a link leads, in Markdown or HTML, and imageTarget
	// where an image comes from.
	linkTarget  = regexp.MustCompile(`\]\(\s*<?([^)>\s]+)|(?m:^\s*\[[^\]]+\]:\s*<?([^>\s]+))|(?i:<a\s[^>]*?href=["']([^"']+))`)
	imageTarget = regexp.MustCompile(`!\[[^\]]*\]\(\s*<?([^)>\s]+)|(?i:<img\s[^>]*?src=["']([^"']+))`)
)

// targets are what re finds in text. A path in the repository comes without
// what is before and after it, as in "./docs/x.md#part".
func targets(re *regexp.Regexp, text string) []string {
	var out []string
	for _, m := range re.FindAllStringSubmatch(text, -1) {
		t := strings.Join(m[1:], "")
		if t, _, _ = strings.Cut(t, "#"); t == "" {
			continue
		}
		if !strings.Contains(t, "://") {
			t = path.Clean(strings.TrimPrefix(t, "/"))
		}
		out = append(out, t)
	}
	return out
}

// isUnwritten reports whether text has the line of a first version. A document may quote it.
func isUnwritten(text string) bool {
	return slices.ContainsFunc(strings.Split(text, "\n"), func(line string) bool {
		return strings.HasPrefix(line, unwritten)
	})
}

func isChangelog(target string) bool {
	target = strings.TrimSuffix(target, "/")
	return path.Base(target) == changelogFile || target == releasesPage || strings.Contains(target, "://") && strings.HasSuffix(target, "/releases")
}

func (d docsStrand) FirstDocuments(title string, p Place) map[string]string {
	out := map[string]string{}
	files := slices.Clone(p.Files)
	needed := d.needed(p)
	for _, doc := range needed {
		if doc.file != "" && !contains(p.Files, doc.file) {
			files = append(files, doc.file)
			out[doc.file] = map[string]string{userGuide: firstUserGuide(title), developerGuide: firstDeveloperGuide}[doc.file]
		}
	}
	if _, lacks := out[readmeFile]; !lacks {
		return out
	}
	needs := func(name string) bool {
		return slices.ContainsFunc(needed, func(d document) bool { return d.name == name })
	}
	readme := "# " + title + "\n\n" + unwrittenLine + "\n<!-- One short paragraph: what it does, and for whom. -->\n"
	if needs("screenshot") {
		readme += "\n<!-- A screenshot, from a file in this repository:\n![What it shows](docs/screenshot.png)\n-->\n"
	}
	readme += "\n## Documentation\n\n"
	for _, l := range docLinks(files) {
		if !l.changelog || needs("changelog") {
			readme += l.line
		}
	}
	out[readmeFile] = readme
	return out
}

func (docsStrand) DocumentIn(file string) string {
	for _, d := range documents() {
		if d.file == file {
			return d.name
		}
	}
	return ""
}

func firstUserGuide(title string) string {
	return "# " + title + " user guide\n\n" + unwrittenLine + `
## Install

<!-- What it needs, and the commands that install it. -->

## First steps

<!-- The shortest way to a first useful result. -->

## Everyday tasks

<!-- One section for each thing people do with it. -->
`
}

const firstDeveloperGuide = "# Developer guide\n\n" + unwrittenLine + `
## Set up

<!-- From a fresh clone to a program that runs: tools, hooks, settings. -->

## Layout

<!-- Where things are, and what depends on what. -->

## Checks

<!-- How to run the tests and the linters, and what a pull request needs. -->

## Release

<!-- What makes a release, and what it publishes. -->
`
