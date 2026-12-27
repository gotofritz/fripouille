# TDD in TypeScript and Svelte

A test is `<file>.test.ts`: beside the file, in `__tests__/`, or in a `tests/`
folder that mirrors `src/`. Without it, `check-tdd.sh` refuses a new module,
except types, configuration, barrels (`index.ts`) and entry points. Keep behavior
out of those.

## RED

<Good>

```ts
test("makes a slug from a title", () => {
  expect(slugFromTitle("Hello, World!")).toBe("hello-world");
});
```

Clear name, tests real behavior, one thing.
</Good>

<Bad>

```ts
test("slug works", () => {
  const slugger = { slug: vi.fn().mockReturnValue("hello-world") };
  slugger.slug("Hello, World!");
  expect(slugger.slug).toHaveBeenCalledOnce();
});
```

Vague name, tests the mock, not the code.
</Bad>

- Name: what it does, as a sentence
- Can't import? Export an empty function, and run it again until it fails on the
  assertion
- For a component, test what the user sees and does: find a button by its label,
  click it, look at the result. Not the component's internals

```bash
make test ARGS="tests/slug.test.ts"
```

## GREEN

<Good>

```ts
export function slugFromTitle(title: string): string {
  return title.toLowerCase().replace(", ", "-").replace("!", "");
}
```

</Good>

<Bad>

```ts
export function slugFromTitle(title: string, options: Partial<SlugOptions> = {}): string {
  // normalize unicode, handle RTL, truncate, strip special chars...
}
```

No test asks for any of that.
</Bad>

```bash
make test
```

## Bug fix

```ts
test("makes an empty slug from a blank title", () => {
  expect(slugFromTitle("  ")).toBe("");
});
```

```text
AssertionError: expected '  ' to be '' // Object.is equality
```

```ts
  const trimmed = title.trim();
  if (trimmed === "") return "";
```

## When stuck

- Huge setup: helpers beside the tests
- Must mock everything: take an interface, and give it an in-memory fake
