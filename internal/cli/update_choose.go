package cli

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/gotofritz/fripouille/internal/add"
	"github.com/gotofritz/fripouille/internal/update"
)

// choose has the user untick what plan adds, and plans those instances again.
// It is false when the input ends before the user goes on.
func choose(ctx context.Context, ask confirmer, opts update.Options, plan update.Plan) (bool, error) {
	shown := map[string]bool{}
	for {
		l := newAddList(plan)
		// Without a unit another may be missing, which the user has not seen yet.
		if !slices.ContainsFunc(l.ids, func(id string) bool { return !shown[id] }) {
			return true, nil
		}
		for _, id := range l.ids {
			shown[id] = true
		}
		ticks, err := ask.Tick(l.groups, l.ticks, "", "Enter alone goes on (run with --yes to skip this step): ")
		if err != nil || ticks == nil {
			return false, err
		}
		n := 0
		for i, items := range l.items {
			of := ticks[n : n+len(items)]
			changed := !slices.Equal(of, l.ticks[n:n+len(items)])
			n += len(items)
			if !changed {
				continue
			}
			var without []add.Item
			for j, item := range items {
				if !of[j] {
					without = append(without, item)
				}
			}
			if plan.Instances[i], err = update.Without(ctx, opts, plan.Instances[i], without); err != nil {
				return false, fmt.Errorf("%s: %w", plan.Instances[i].Name, err)
			}
		}
	}
}

// addList is a plan as the list the user ticks: a group for each instance.
type addList struct {
	groups []group
	// items are the rows of each group, and ids those of them that are added.
	items [][]add.Item
	ids   []string
	ticks []bool
}

func newAddList(plan update.Plan) addList {
	var l addList
	for _, ip := range plan.Instances {
		ticked := map[add.Item]string{}
		for _, u := range ip.Added.Units {
			ticked[u] = fmt.Sprintf("adds version %d", u.Version)
			if u.Version == 0 {
				ticked[u] = "adds the block that frip works out"
			}
		}
		for _, d := range ip.Added.Documents {
			ticked[d] = "adds a first one, for you to write"
		}
		items := slices.Concat(ip.Added.Units, ip.Added.Documents, ip.Without)
		slices.SortFunc(items, func(a, b add.Item) int {
			return strings.Compare(rowOrder(a), rowOrder(b))
		})
		g := group{name: ip.Name, text: otherwise(ip, len(items) > 0)}
		for _, item := range items {
			text, adds := ticked[item]
			l.ticks = append(l.ticks, adds)
			if adds {
				l.ids = append(l.ids, ip.Name+" "+item.Component+" "+item.Key)
			} else {
				text = fmt.Sprintf("adds version %d", item.Version)
				if item.Version == 0 {
					text = "adds a first one"
				}
			}
			named := add.Item{Component: item.Component, Key: item.Key}
			g.rows = append(g.rows, row{name: named.String(), ticked: text, unticked: "recorded as not needed"})
		}
		l.groups = append(l.groups, g)
		l.items = append(l.items, items)
	}
	return l
}

// rowOrder puts the top folder first.
func rowOrder(i add.Item) string {
	if i.Component == "." {
		return " " + i.Key
	}
	return i.Component + " " + i.Key
}

// otherwise says what happens to ip besides what it adds.
func otherwise(ip update.InstancePlan, adds bool) string {
	var updates, rest []string
	for _, u := range ip.Units {
		name := add.Item{Component: u.Component, Key: u.Key}.String()
		switch {
		case u.Computed:
			updates = append(updates, name)
		case len(u.Conflicts) > 0:
			rest = append(rest, fmt.Sprintf("conflict in %s %d -> %d", name, u.From, u.To))
		default:
			updates = append(updates, fmt.Sprintf("%s %d -> %d", name, u.From, u.To))
		}
	}
	if len(updates) > 0 {
		rest = append([]string{"updates " + add.And(updates)}, rest...)
	}
	switch {
	case ip.Err != nil:
		return "failed: " + ip.Err.Error()
	case ip.OpenPull != "":
		return "skipped, a pull request from frip is still open: " + ip.OpenPull
	case len(rest) > 0:
		return strings.Join(rest, "; ")
	case adds:
		return ""
	case len(ip.Warnings) > 0:
		return "warning: " + ip.Warnings[0]
	}
	return "nothing to do"
}
