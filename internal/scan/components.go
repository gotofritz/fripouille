package scan

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/gotofritz/fripouille/internal/discover"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/ignore"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/report"
	"github.com/gotofritz/fripouille/internal/stack"
)

// skippedFolders are dependency and build folders the fallback walk never
// enters. With git, each repository's ignore rules decide instead.
func skippedFolders() map[string]bool {
	return map[string]bool{
		"node_modules": true, "vendor": true, ".venv": true, "venv": true, ".build": true,
		".terraform": true, "dist": true, "build": true, "target": true, "DerivedData": true,
	}
}

// fileLister says where component search gets a project's files from.
type fileLister struct {
	git      *gitx.Runner // nil when git is not available
	maxDepth int
	ignore   *ignore.Matcher
}

// githubFolder is a hidden folder whose files are listed, at the top of a
// project. Component search does not look in it.
const githubFolder = ".github"

// inAgentFolder reports whether file is in one of the folders that configure
// coding agents, at the top of a project. All their files are listed, hidden
// or not, and component search does not look in them.
func inAgentFolder(file string) bool {
	top, _, inside := strings.Cut(file, "/")
	return inside && slices.Contains([]string{".agents", ".claude", ".gemini"}, top)
}

// files lists the files frip considers in project p: git's
// view when the project has git, a bounded walk otherwise.
func (l fileLister) files(ctx context.Context, p discover.Project) ([]string, []string) {
	var warnings []string
	var files []string
	listed := false
	if p.HasGit && l.git != nil {
		var err error
		if files, err = l.git.Files(ctx, p.Path); err == nil {
			listed = true
		} else {
			warnings = append(warnings, fmt.Sprintf("%s: git could not list files (%v): walking the folder instead", p.Name, err))
		}
	}
	if !listed {
		walked, err := walkFiles(p.Path, l.maxDepth+3)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s: %v", p.Name, err))
		}
		files = walked
	}
	return keep(files, p.Path, l.ignore), warnings
}

// keep drops files in hidden folders, other than .github and the agents' at the
// top, and files the ignored list matches.
// dir is the project's absolute path.
func keep(files []string, dir string, m *ignore.Matcher) []string {
	out := []string{}
	for _, f := range files {
		if !inAgentFolder(f) && inHiddenFolder(strings.TrimPrefix(f, githubFolder+"/")) || m.MatchAbs(filepath.Join(dir, filepath.FromSlash(f)), false) {
			continue
		}
		out = append(out, f)
	}
	return out
}

// ownFiles drops the files of the top hidden folders that are listed.
func ownFiles(files []string) []string {
	return slices.DeleteFunc(slices.Clone(files), func(f string) bool { return strings.HasPrefix(f, githubFolder+"/") || inAgentFolder(f) })
}

func inHiddenFolder(file string) bool {
	segs := strings.Split(file, "/")
	for _, seg := range segs[:len(segs)-1] {
		if strings.HasPrefix(seg, ".") {
			return true
		}
	}
	return false
}

// walkFiles lists regular files under dir down to maxDepth levels, without
// following symbolic links and skipping hidden folders (other than .github and
// the agents' at the top, where links are listed too, at any depth),
// dependency and build folders, and nested repositories.
func walkFiles(dir string, maxDepth int) ([]string, error) {
	skip := skippedFolders()
	var files []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, relErr := filepath.Rel(dir, p)
		if relErr != nil {
			return relErr
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel == "." {
				return nil
			}
			if (rel == githubFolder || inAgentFolder(rel+"/")) && !hasGitDir(p) {
				return nil
			}
			if strings.HasPrefix(d.Name(), ".") || skip[d.Name()] || strings.Count(rel, "/")+1 >= maxDepth || hasGitDir(p) {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type().IsRegular() || inAgentFolder(rel) && d.Type() == fs.ModeSymlink {
			files = append(files, rel)
		}
		return nil
	})
	sort.Strings(files)
	return files, err
}

func hasGitDir(dir string) bool {
	_, err := os.Lstat(filepath.Join(dir, ".git"))
	return err == nil
}

// components merges detected components with the project's declarations.
func components(found []stack.Component, inst instance.File, name string) (map[string]report.Component, []string) {
	var warnings []string
	out := map[string]report.Component{}
	for _, c := range found {
		out[c.Path] = report.Component{
			Exists: true, Languages: c.Languages, Tools: c.Tools,
			Tags: c.Tags, TagsDetected: c.Tags, Evidence: c.Evidence,
		}
	}
	paths := make([]string, 0, len(inst.Components))
	for p := range inst.Components {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		c, ok := out[p]
		if !ok {
			c = report.Component{Tags: []string{}, TagsDetected: []string{}}
		}
		if inst.Components[p] != nil {
			c.TagsDeclared = []string{}
			for _, tag := range inst.Components[p] {
				if !slices.Contains(stack.Tags(), tag) {
					warnings = append(warnings, fmt.Sprintf("%s: %s: component %s: unknown tag %q (known: %s)",
						name, instance.FileName, p, tag, strings.Join(stack.Tags(), ", ")))
					continue
				}
				c.TagsDeclared = append(c.TagsDeclared, tag)
			}
			slices.Sort(c.TagsDeclared)
			c.TagsDeclared = slices.Compact(c.TagsDeclared)
			c.Tags = c.TagsDeclared
		}
		out[p] = c
	}
	return out, warnings
}
