package stack_test

import (
	"reflect"
	"testing"

	"github.com/gotofritz/fripouille/internal/stack"
)

func find(files ...string) []stack.Component {
	return stack.Find(files, stack.Options{MaxDepth: 2})
}

func byPath(t *testing.T, comps []stack.Component, path string) stack.Component {
	t.Helper()
	for _, c := range comps {
		if c.Path == path {
			return c
		}
	}
	t.Fatalf("no component %q in %+v", path, comps)
	return stack.Component{}
}

func paths(comps []stack.Component) []string {
	out := []string{}
	for _, c := range comps {
		out = append(out, c.Path)
	}
	return out
}

func TestFind_components(t *testing.T) {
	tests := []struct {
		name  string
		files []string
		want  []string
	}{
		{name: "single component at the root", files: []string{"go.mod", "main.go"}, want: []string{"."}},
		{name: "several components", files: []string{"extension/package.json", "server/pyproject.toml", "terraform/github/main.tf", "README.md"}, want: []string{"extension", "server", "terraform/github"}},
		{name: "no manifest", files: []string{"README.md"}, want: []string{}},
		{name: "xcode project as manifest", files: []string{"App/Luthor.xcodeproj/project.pbxproj"}, want: []string{"App"}},
		{name: "terraform module folded in", files: []string{"infra/main.tf", "infra/modules/repo/main.tf"}, want: []string{"infra"}},
		{name: "deeper than max depth", files: []string{"a/b/c/go.mod"}, want: []string{}},
		{name: "every manifest", files: []string{"a/go.mod", "b/package.json", "c/pyproject.toml", "d/setup.py", "e/requirements.txt", "f/Package.swift", "g/Cargo.toml", "h/lakefile.lean", "i/lakefile.toml", "j/W.xcworkspace/contents.xcworkspacedata", "k/x.tf"}, want: []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"}},
		{name: "refiners alone are not manifests", files: []string{"a/tsconfig.json", "b/lean-toolchain", "c/uv.lock"}, want: []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := paths(find(tt.files...)); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("components = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFind_languages(t *testing.T) {
	tests := []struct {
		name  string
		files []string
		want  []string
	}{
		{"go", []string{"go.mod"}, []string{"go"}},
		{"python pyproject", []string{"pyproject.toml"}, []string{"python"}},
		{"python setup", []string{"setup.py"}, []string{"python"}},
		{"python requirements", []string{"requirements.txt", "requirements-dev.txt"}, []string{"python"}},
		{"typescript", []string{"package.json", "tsconfig.json"}, []string{"typescript"}},
		{"typescript node config", []string{"package.json", "tsconfig.node.json"}, []string{"typescript"}},
		{"javascript", []string{"package.json"}, []string{"javascript"}},
		{"two languages", []string{"pyproject.toml", "package.json"}, []string{"javascript", "python"}},
		{"swift package", []string{"Package.swift"}, []string{"swift"}},
		{"swift xcode", []string{"L.xcodeproj/project.pbxproj"}, []string{"swift"}},
		{"rust", []string{"Cargo.toml"}, []string{"rust"}},
		{"lean", []string{"lakefile.toml", "lean-toolchain"}, []string{"lean"}},
		{"terraform", []string{"main.tf"}, []string{"terraform"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := byPath(t, find(tt.files...), ".").Languages; !reflect.DeepEqual(got, tt.want) {
				t.Errorf("languages = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFind_tools(t *testing.T) {
	files := []string{"pyproject.toml", "uv.lock", "poetry.lock", "package.json", "package-lock.json", "pnpm-lock.yaml", "yarn.lock", "bun.lockb", "GNUmakefile", "Dockerfile"}
	want := []string{"bun", "docker", "make", "npm", "pnpm", "poetry", "uv", "yarn"}
	if got := byPath(t, find(files...), ".").Tools; !reflect.DeepEqual(got, want) {
		t.Errorf("tools = %v, want %v", got, want)
	}
	if got := byPath(t, find("server/pyproject.toml", "server/uv.lock"), "server").Tools; !reflect.DeepEqual(got, []string{"uv"}) {
		t.Errorf("python with uv: tools = %v", got)
	}
	if got := byPath(t, find("go.mod"), ".").Tools; got == nil || len(got) != 0 {
		t.Errorf("no tools = %#v, want empty non-nil", got)
	}
}

func TestFind_function(t *testing.T) {
	tests := []struct {
		name  string
		files []string
		want  string
	}{
		{"browser extension with a preview app", []string{"package.json", "wxt.config.ts", "preview/vite.config.ts"}, "browser-extension"},
		{"django app", []string{"pyproject.toml", "manage.py"}, "django-app"},
		{"xcode app", []string{"Package.swift", "L.xcodeproj/project.pbxproj"}, "app"},
		{"single page app", []string{"package.json", "vite.config.ts"}, "spa"},
		{"go command", []string{"go.mod", "cmd/frip/main.go"}, "cli"},
		{"go main", []string{"go.mod", "main.go"}, "cli"},
		{"wxt beats vite", []string{"package.json", "vite.config.ts", "wxt.config.ts"}, "browser-extension"},
		{"nothing tells", []string{"pyproject.toml", "uv.lock"}, "unknown"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := byPath(t, find(tt.files...), ".").Function; got != tt.want {
				t.Errorf("function = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFind_evidence(t *testing.T) {
	c := byPath(t, find("App/Luthor.xcodeproj/project.pbxproj", "App/Sources/x.swift"), "App")
	if want := []string{"App/Luthor.xcodeproj"}; !reflect.DeepEqual(c.Evidence, want) {
		t.Errorf("evidence = %v, want %v", c.Evidence, want)
	}
	c = byPath(t, find("ui/package.json", "ui/pnpm-lock.yaml", "ui/tsconfig.json", "ui/vite.config.ts", "ui/src/main.ts"), "ui")
	want := []string{"ui/package.json", "ui/pnpm-lock.yaml", "ui/tsconfig.json", "ui/vite.config.ts"}
	if !reflect.DeepEqual(c.Evidence, want) {
		t.Errorf("evidence = %v, want %v", c.Evidence, want)
	}
}

func TestFind_nestedComponentsKeepTheirOwnFiles(t *testing.T) {
	comps := find("package.json", "wxt.config.ts", "server/pyproject.toml", "server/manage.py")
	if got := byPath(t, comps, ".").Languages; !reflect.DeepEqual(got, []string{"javascript"}) {
		t.Errorf(". languages = %v", got)
	}
	if got := byPath(t, comps, "server").Function; got != "django-app" {
		t.Errorf("server function = %q", got)
	}
}

func TestFunctions(t *testing.T) {
	got := stack.Functions()
	want := []string{"app", "browser-extension", "cli", "django-app", "fastapi-app", "github-settings", "library", "rest-server", "spa", "unknown"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Functions() = %v, want %v", got, want)
	}
	got[0] = "x"
	if stack.Functions()[0] != "app" {
		t.Error("Functions() shares its slice between calls")
	}
	if !stack.IsFunction("spa") || stack.IsFunction("webapp") {
		t.Error("IsFunction is wrong")
	}
}

func TestLanguages(t *testing.T) {
	got := stack.Languages()
	want := []string{"go", "javascript", "lean", "python", "rust", "swift", "terraform", "typescript"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Languages() = %v, want %v", got, want)
	}
}
