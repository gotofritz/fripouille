package strand

import (
	"path"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

const workflowsDir = ".github/workflows"

// titleCheck is the job of the shared pr-title workflow. The settings require
// it by themselves.
const titleCheck = "Conventional Commit title"

// Workflows are the workflows of a repository that a default branch could
// wait for, sorted by file name.
type Workflows []workflow

type workflow struct {
	file string
	// pull is what `pull_request` is set to; nil when it does not start it.
	pull *pullTrigger
	jobs []job
}

type pullTrigger struct {
	Paths          words `yaml:"paths"`
	PathsIgnore    words `yaml:"paths-ignore"`
	Branches       words `yaml:"branches"`
	BranchesIgnore words `yaml:"branches-ignore"`
	Types          words `yaml:"types"`
}

type job struct {
	RunsOn   any    `yaml:"runs-on"`
	Name     string `yaml:"name"`
	If       string `yaml:"if"`
	Uses     string `yaml:"uses"`
	Strategy struct {
		Matrix yaml.Node `yaml:"matrix"`
	} `yaml:"strategy"`
}

// words is a list, which YAML files also write as a single word.
type words []string

func (w *words) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		*w = words{n.Value}
		return nil
	}
	return n.Decode((*[]string)(w))
}

// IsWorkflow reports whether rel, from the repository's top folder, is a
// workflow file.
func IsWorkflow(rel string) bool {
	return path.Dir(rel) == workflowsDir && (path.Ext(rel) == ".yml" || path.Ext(rel) == ".yaml")
}

// ReadWorkflows reads the workflows among files, the text of each by its path
// from the repository's top folder. It leaves out those of units that a
// default branch need not wait for. broken are the paths it cannot read.
func ReadWorkflows(files map[string]string) (ws Workflows, broken []string) {
	for _, p := range sortedKeys(files) {
		if !IsWorkflow(p) || neverRequired(p) {
			continue
		}
		w, err := readWorkflow(path.Base(p), files[p])
		if err != nil {
			broken = append(broken, p)
			continue
		}
		ws = append(ws, w)
	}
	return ws, broken
}

// HasMacOSJob reports whether a job of the workflows among files, texts as for
// ReadWorkflows, runs on macOS.
func HasMacOSJob(files map[string]string) bool {
	for p, text := range files {
		if !IsWorkflow(p) {
			continue
		}
		w, err := readWorkflow(path.Base(p), text)
		if err == nil && slices.ContainsFunc(w.jobs, job.onMacOS) {
			return true
		}
	}
	return false
}

// onMacOS goes by the names GitHub gives its macOS runners. A job that takes
// its runner from its matrix has them there.
func (j job) onMacOS() bool {
	labels := texts(j.RunsOn)
	if slices.ContainsFunc(labels, func(l string) bool { return strings.Contains(l, "matrix.") }) {
		var matrix any
		if err := j.Strategy.Matrix.Decode(&matrix); err == nil {
			labels = append(labels, texts(matrix)...)
		}
	}
	return slices.ContainsFunc(labels, func(l string) bool {
		return strings.HasPrefix(l, "macos-") || strings.HasPrefix(l, "xcode-")
	})
}

// texts are the strings anywhere in a YAML value, but for keys.
func texts(v any) []string {
	var out []string
	switch v := v.(type) {
	case string:
		out = append(out, v)
	case []any:
		for _, e := range v {
			out = append(out, texts(e)...)
		}
	case map[string]any:
		for _, e := range v {
			out = append(out, texts(e)...)
		}
	}
	return out
}

func neverRequired(rel string) bool {
	for _, u := range githubUnits() {
		if u.neverRequired && u.holds(rel) {
			return true
		}
	}
	return false
}

func readWorkflow(file, text string) (workflow, error) {
	w := workflow{file: file}
	var raw struct {
		On   yaml.Node `yaml:"on"`
		Jobs yaml.Node `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(text), &raw); err != nil {
		return w, err
	}
	const trigger = "pull_request"
	if raw.On.Kind == yaml.MappingNode {
		var on map[string]yaml.Node
		if err := raw.On.Decode(&on); err != nil {
			return w, err
		}
		if n, ok := on[trigger]; ok {
			w.pull = &pullTrigger{}
			if err := n.Decode(w.pull); err != nil {
				return w, err
			}
		}
	} else if !raw.On.IsZero() {
		var on words
		if err := raw.On.Decode(&on); err != nil {
			return w, err
		}
		if contains(on, trigger) {
			w.pull = &pullTrigger{}
		}
	}
	if raw.Jobs.Kind != yaml.MappingNode {
		return w, nil
	}
	for i := 0; i+1 < len(raw.Jobs.Content); i += 2 {
		var j job
		if err := raw.Jobs.Content[i+1].Decode(&j); err != nil {
			return w, err
		}
		if j.Name == "" {
			j.Name = raw.Jobs.Content[i].Value
		}
		w.jobs = append(w.jobs, j)
	}
	return w, nil
}

// NotRequired are the file names of the workflows that run on every pull
// request into branch and have no job among checks, those that branch
// requires, but for the ones in onPurpose.
func (ws Workflows) NotRequired(branch string, checks, onPurpose []string) []string {
	var out []string
	for _, w := range ws.everyPull(branch, onPurpose) {
		if !w.reports(checks) {
			out = append(out, w.file)
		}
	}
	return out
}

func (ws Workflows) everyPull(branch string, except []string) Workflows {
	var out Workflows
	for _, w := range ws {
		if !contains(except, w.file) && w.pull != nil && w.pull.every(branch) && w.unconditional() {
			out = append(out, w)
		}
	}
	return out
}

// every reports whether no filter can skip a pull request into branch, or a
// new commit on one.
func (p pullTrigger) every(branch string) bool {
	return len(p.Paths)+len(p.PathsIgnore) == 0 &&
		(len(p.Branches) == 0 || selects(p.Branches, branch)) &&
		!selects(p.BranchesIgnore, branch) &&
		(len(p.Types) == 0 || contains(p.Types, "synchronize"))
}

// selects reports whether GitHub's patterns select branch: the last one that
// matches decides, and "!" takes it out.
func selects(patterns []string, branch string) bool {
	selected := false
	for _, p := range patterns {
		pattern, out := strings.CutPrefix(p, "!")
		var expr strings.Builder
		for i, part := range strings.Split(pattern, "**") {
			if i > 0 {
				expr.WriteString(".*")
			}
			expr.WriteString(strings.ReplaceAll(regexp.QuoteMeta(part), `\*`, "[^/]*"))
		}
		if matches(expr.String(), branch) {
			selected = !out
		}
	}
	return selected
}

func matches(expr, s string) bool {
	ok, err := regexp.MatchString("^(?:"+expr+")$", s)
	return ok && err == nil
}

// unconditional reports whether some job runs whatever the pull request is.
func (w workflow) unconditional() bool {
	for _, j := range w.jobs {
		if j.always() {
			return true
		}
	}
	return false
}

func (w workflow) reports(checks []string) bool {
	for _, j := range w.jobs {
		for _, c := range checks {
			if matches(j.checks(), c) {
				return true
			}
		}
	}
	return false
}

var alwaysIf = regexp.MustCompile(`^(\$\{\{\s*)?always\(\)(\s*\}\})?$`)

func (j job) always() bool { return j.If == "" || alwaysIf.MatchString(j.If) }

var expression = regexp.MustCompile(`\$\{\{.*?\}\}`)

// checks is an expression that matches the names of the checks the job
// reports: a matrix adds its values to the name, and a called workflow its
// own jobs.
func (j job) checks() string {
	parts := expression.Split(j.Name, -1)
	for i, p := range parts {
		parts[i] = regexp.QuoteMeta(p)
	}
	expr := strings.Join(parts, ".*")
	if !j.Strategy.Matrix.IsZero() {
		expr += `( \(.*\))?`
	}
	if j.Uses != "" {
		expr += " / .*"
	}
	return expr
}

// plain reports whether the job reports one check, called as the job is.
func (j job) plain() bool {
	return j.Uses == "" && j.Strategy.Matrix.IsZero() && !expression.MatchString(j.Name)
}

// checks are the names of the jobs that run on every pull request into branch,
// and of the others of the same workflows, once each. The title check is in
// neither.
func (ws Workflows) checks(branch string, except []string) (names, others []string) {
	for _, w := range ws.everyPull(branch, except) {
		for _, j := range w.jobs {
			switch {
			case j.Name == titleCheck || contains(names, j.Name) || contains(others, j.Name):
			case j.always() && j.plain():
				names = append(names, j.Name)
			default:
				others = append(others, j.Name)
			}
		}
	}
	return names, others
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
