package adopt

import (
	"context"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gotofritz/fripouille/internal/fingerprint"
	"github.com/gotofritz/fripouille/internal/gitx"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/pulls"
	"github.com/gotofritz/fripouille/internal/scan"
	"github.com/gotofritz/fripouille/internal/strand"
)

// onGitHub is the instance here as its default branch on GitHub has it, and
// where a pull request starts from.
func onGitHub(ctx context.Context, opts Options, h hub.Hub, here scan.Located) (source, pulls.Start, error) {
	if err := opts.Pulls.GitHub.SignedIn(ctx); err != nil {
		return source{}, pulls.Start{}, err
	}
	start, err := pulls.Find(ctx, *opts.Pulls, here.Dir)
	switch {
	case errors.Is(err, pulls.ErrNoOrigin):
		return source{}, start, fmt.Errorf("%s: %w: leave --pr out", here.Name, err)
	case err != nil:
		return source{}, start, err
	case start.Open != "":
		return source{}, start, fmt.Errorf("a pull request from frip is still open, merge or close it first: %s", start.Open)
	}
	src := source{rev: start.Head, base: start.Base, local: here.Files}
	src.Located, err = scan.LocateAt(ctx, here.Dir, start.Head, opts.Config, opts.Git, h)
	if errors.Is(err, scan.ErrNoInstance) {
		return source{}, start, fmt.Errorf("%s of %s on GitHub has no %s: commit and push it first", start.Base, start.Repo, instance.FileName)
	} else if err != nil {
		return source{}, start, err
	}
	if src.yml, err = opts.Git.FileAt(ctx, here.Dir, start.Head, instance.FileName); err != nil {
		return source{}, start, err
	}
	src.inst, _ = instance.Parse(src.yml)
	return src, start, nil
}

// sameHere fails when the files of a unit in the folder are not those in src's
// commit, where the unit is u: empty when it is not there.
func (src source) sameHere(ctx context.Context, opts Options, ref Ref, comp string, u strand.Unit) error {
	readHere := func(f string) ([]byte, error) {
		return gitx.ReadFile(filepath.Join(src.Dir, filepath.FromSlash(comp), filepath.FromSlash(f)))
	}
	here := src
	here.Files = src.local
	files := here.files(ref.Strand, comp, func(f string) string {
		data, err := readHere(f)
		if err != nil {
			return ""
		}
		return string(data)
	})
	local, _ := findUnit(ref.Strand, ref.Name, comp, src.Name, files) //nolint:errcheck // a unit that is not here has no files
	all := append(slices.Clone(u.Files), local.Files...)
	slices.Sort(all)
	var differ []string
	for _, f := range slices.Compact(all) {
		there, errThere := opts.Git.FileAt(ctx, src.Dir, src.rev, path.Join(comp, f))
		here, errHere := readHere(f)
		if u.Block != "" && errThere == nil && errHere == nil {
			// The rest of the file is not adopted, and may differ.
			there, errThere = u.Of(there)
			here, errHere = u.Of(here)
		}
		if errThere != nil || errHere != nil || fingerprint.Of(there) != fingerprint.Of(here) {
			differ = append(differ, path.Join(comp, f))
		}
	}
	if len(differ) == 0 {
		return nil
	}
	return fmt.Errorf("%s: not the same here as on %s on GitHub: merge your edit first, or pull if this folder is behind", strings.Join(differ, ", "), src.base)
}

// inRepository keys the files of a version by their path in the repository.
func inRepository(files map[string][]byte, comp string, u strand.Unit) map[string][]byte {
	out := make(map[string][]byte, len(files))
	for f, data := range files {
		out[path.Join(comp, u.Base, f)] = data
	}
	return out
}

// record plans the change to the instance file, if src does not have it.
func (p *Plan) record(src source) error {
	yml := src.yml
	for _, u := range p.Units {
		if have := src.inst.Synced[u.Component][u.Unit]; have.Version == u.Version && have.Path == u.synced.Path {
			continue
		}
		var err error
		if yml, err = instance.WithSynced(yml, u.Component, u.Unit, u.synced); err != nil {
			return err
		}
		p.Files = map[string][]byte{instance.FileName: yml}
	}
	return nil
}

// Open saves the versions in the store and opens the pull request of p, a
// plan made with opts.Pulls.
func Open(ctx context.Context, opts Options, p Plan) (pulls.Pull, error) {
	if err := save(ctx, opts, p); err != nil {
		return pulls.Pull{}, err
	}
	title, body := describe(p)
	// Workflow stays empty: the instance file is not part of any settings.
	pull, err := pulls.Open(ctx, *opts.Pulls, pulls.Change{
		Start: p.start, Name: p.Units[0].Instance, Dir: p.dir, Files: p.Files,
		Branch: pulls.AdoptPrefix, Title: title, Body: body,
	})
	if err != nil {
		return pull, fmt.Errorf("the store has the version, but not the pull request, so run this again to open it: %w", err)
	}
	return pull, nil
}

// describe is the title and the description of p's pull request.
func describe(p Plan) (title, body string) {
	var names []string
	var b strings.Builder
	b.WriteString("Records what `frip adopt` saved in the store:\n\n")
	for _, u := range p.Units {
		name, line := fmt.Sprintf("%s v%d", u.Unit, u.Version), fmt.Sprintf("- `%s` version %d", u.Unit, u.Version)
		if u.Component != "." {
			name += " from " + u.Component
			line += ", from `" + u.Component + "`"
		}
		if !u.Created {
			line += ", which was there already"
		}
		names = append(names, name)
		b.WriteString(line + "\n")
	}
	const start = "chore: frip adopt "
	return pulls.Subject(start+strings.Join(names, ", "), start+pulls.Count(len(names), "unit")), b.String()
}
