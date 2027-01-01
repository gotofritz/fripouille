package setup

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/instance"
	"github.com/gotofritz/fripouille/internal/pulls"
	"github.com/gotofritz/fripouille/internal/scan"
	"github.com/gotofritz/fripouille/internal/stack"
	"github.com/gotofritz/fripouille/internal/strand"
)

// makeEvery plans what the instance in lacks of every strand, for one commit.
func makeEvery(ctx context.Context, opts Options, h hub.Hub, in scan.Located, start *pulls.Start) (Plan, error) {
	p := Plan{Subject: in.Name}
	switch out := opts.Outside; {
	case opts.Component != "":
		return Plan{}, errOneStrand
	case out.Renew || out.Org != "" || out.Workspace != "":
		return Plan{}, errors.New("--renew, --org and --workspace are for frip setup github")
	}
	whole := filesPlanner{opts: opts, hub: h, in: in, from: start}
	if err := whole.every(ctx, &p); err != nil {
		return p, err
	}
	err := whole.plan(ctx, &p)
	return p, err
}

// every fills f with all the strands, each planned for the branch as the ones
// before it leave it.
func (f *filesPlanner) every(ctx context.Context, p *Plan) (err error) {
	f.files, f.reworked = map[string][]byte{}, map[string]string{}
	if f.yml, err = f.fileAt(ctx, instance.FileName); err != nil {
		return err
	}
	f.without = f.yml
	if !slices.ContainsFunc(slices.Collect(maps.Values(f.hub.Units)), func(u hub.Unit) bool { return u.Latest() > 0 }) {
		return errors.New("the store has no units: adopt one first, such as with frip adopt make go in a repository that has it")
	}
	for _, s := range strand.All() {
		uz, ok := s.(strand.Unitizer)
		if !ok {
			continue
		}
		opts := f.opts
		opts.Strand = s
		names := uz.UnitNames(stack.Languages())
		outside := slices.Clone(names)
		names = slices.DeleteFunc(names, func(n string) bool { return needsOutside(s, n) })
		one := newFilesPlanner(opts, f.hub, f.onBranch(), f.from, names)
		one.unmade, one.before = f.unmade, maps.Clone(f.before)
		if one.before == nil {
			one.before = map[string][]byte{}
		}
		maps.Copy(one.before, f.files)
		one.inst, _ = instance.Parse(f.yml)
		if err := one.fill(ctx, p, nil); err != nil {
			return err
		}
		for _, n := range outside {
			if needsOutside(s, n) && stored(s, n, f.hub) && !one.notNeeded(".", n) && slices.Contains(one.lacks(ctx, "."), n) {
				p.Notes = append(p.Notes, fmt.Sprintf("%s needs more than files: run %s for it", strand.UnitKey(s, n), command(s)))
			}
		}
		if err := f.take(one); err != nil {
			return err
		}
	}
	return nil
}

// take adds what one puts on the branch.
func (f *filesPlanner) take(one filesPlanner) error {
	maps.Copy(f.files, one.files)
	f.yml = one.yml
	f.first = append(f.first, one.first...)
	f.leave = append(f.leave, one.leave...)
	for _, file := range one.blocks {
		if !slices.Contains(f.first, file) {
			f.blocks = append(f.blocks, file)
		}
	}
	for i, u := range one.keys {
		if err := f.record(u, one.versions[i]); err != nil {
			return err
		}
	}
	for file, key := range one.reworked {
		if !slices.Contains(f.keys, placed{".", key}) {
			f.reworked[file] = key
		}
	}
	return nil
}
