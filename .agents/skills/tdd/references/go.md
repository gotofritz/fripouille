# TDD in Go

A test is in `<file>_test.go`, in the same folder. Without one in the folder,
`check-tdd.sh` refuses a new file, except in `cmd/`.

## RED

<Good>

```go
func TestSlugFromTitle_basic(t *testing.T) {
	got := SlugFromTitle("Hello, World!")
	if want := "hello-world"; got != want {
		t.Errorf("SlugFromTitle() = %q, want %q", got, want)
	}
}
```

Clear name, tests real behavior, one thing.
</Good>

<Bad>

```go
func TestSlug(t *testing.T) {
	m := &mockSlugger{result: "hello-world"}
	m.Slug("Hello, World!")
	if m.calls != 1 {
		t.Errorf("calls = %d, want 1", m.calls)
	}
}
```

Vague name, tests the mock, not the code.
</Bad>

- Name: `Test<Unit>_<scenario>`, or a `name` for each case of a table-driven test
- Doesn't compile? Add a function that returns the zero value, and run it again
  until it fails on the assertion

```bash
make test ARGS="./internal/recipes -run TestSlugFromTitle_basic -v"
```

## GREEN

<Good>

```go
func SlugFromTitle(title string) string {
	return strings.NewReplacer(", ", "-", "!", "").Replace(strings.ToLower(title))
}
```

</Good>

<Bad>

```go
func SlugFromTitle(title string, opts ...SlugOption) string {
	// normalize unicode, handle RTL, truncate, strip special chars...
}
```

No test asks for any of that.
</Bad>

```bash
make test
```

## Bug fix

```go
func TestSlugFromTitle_blankInput(t *testing.T) {
	if got := SlugFromTitle("  "); got != "" {
		t.Errorf("SlugFromTitle() = %q, want empty", got)
	}
}
```

```text
--- FAIL: TestSlugFromTitle_blankInput (0.00s)
    slug_test.go:17: SlugFromTitle() = "  ", want empty
```

```go
	title = strings.TrimSpace(title)
	if title == "" {
		return ""
	}
```

## When stuck

- Huge setup: helpers in the `_test.go` file, marked `t.Helper()`
- Must mock everything: take an interface, and give it a fake. For HTTP, use
  `net/http/httptest`
