package add

import (
	"context"
	"errors"
	"maps"
	"slices"

	"github.com/gotofritz/fripouille/internal/config"
	"github.com/gotofritz/fripouille/internal/hub"
	"github.com/gotofritz/fripouille/internal/scan"
)

// First plans everything for a repository called name that so far has only
// o.Before. The Files of its plan are all of them, those too.
func First(ctx context.Context, o Options, cfg config.Config, name string) (Plan, error) {
	if !slices.ContainsFunc(slices.Collect(maps.Values(o.Hub.Units)), func(u hub.Unit) bool { return u.Latest() > 0 }) {
		return Plan{}, errors.New("the store has no units: adopt one first, such as with frip adopt make go in a repository that has it")
	}
	o.In, o.Rev = scan.LocateFiles(name, o.Before, cfg), ""
	p, err := Make(ctx, o)
	if err != nil {
		return Plan{}, err
	}
	all := maps.Clone(o.Before)
	maps.Copy(all, p.Files)
	maps.DeleteFunc(all, func(_ string, content []byte) bool { return content == nil })
	p.Files = all
	return p, nil
}
