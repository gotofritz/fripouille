# TDD in Swift

Tests use Swift Testing (`import Testing`). Those of `Sources/<Module>` are in
`Tests/<Module>Tests`. Without one there, `check-tdd.sh` refuses a file of the
module.

## RED

<Good>

```swift
@Suite("Given a title with punctuation")
struct PunctuatedTitleTests {
  @Test("its slug has hyphens only")
  func slugHasHyphensOnly() {
    #expect(slug(from: "Hello, World!") == "hello-world")
  }
}
```

Reads as a sentence, tests real behavior, one thing.
</Good>

<Bad>

```swift
@Test func test1() {
  let slugger = MockSlugger(result: "hello-world")
  _ = slugger.slug(from: "Hello, World!")
  #expect(slugger.callCount == 1)
}
```

Vague name, tests the mock, not the code.
</Bad>

- Names: the suite is the situation, the test is the outcome. The function's name
  stays short, for `--filter`
- Doesn't compile? Add the smallest stub, and run it again until it fails on the
  expectation

```bash
swift test --filter slugHasHyphensOnly
```

## GREEN

<Good>

```swift
func slug(from title: String) -> String {
  title.lowercased().replacing(", ", with: "-").replacing("!", with: "")
}
```

</Good>

<Bad>

```swift
func slug(from title: String, options: SlugOptions = .default) throws -> String {
  // normalize unicode, handle RTL, truncate, strip special chars...
}
```

No test asks for any of that.
</Bad>

```bash
make test
```

## Bug fix

```swift
@Test("a blank title has an empty slug")
func blankTitleHasEmptySlug() {
  #expect(slug(from: "  ") == "")
}
```

```text
✘ Expectation failed: (slug(from: "  ") → "  ") == ""
```

```swift
  let title = title.trimmingCharacters(in: .whitespaces)
```

## When stuck

- Huge setup: builders in a target for test support
- Must mock everything: take a protocol, and give it an in-memory fake. Inject
  the clock and anything that makes IDs
