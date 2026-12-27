# Swift

Shared, and managed by frip: don't edit this file here.

- `make lint`: `swift-format` and SwiftLint; `make fmt` formats.
- Swift 6, strict concurrency. Value types for data, `Sendable` where shared.
- Keep logic in a Swift package that builds and tests with `swift test`, without Xcode. It never imports SwiftUI or AppKit.
- Keep views thin; test their view models.
- No force unwraps or `try!` outside tests.
- No singletons or mutable globals; inject the clock, ID generator, storage and network.
- Throw typed errors; no `try?` where a failure matters.
- Short doc comments, only for public or non-obvious declarations.
- Justify every lint suppression.
- Secrets go in the Keychain, never in files or `UserDefaults`.
- Commit `Package.resolved`; change it only to update a dependency.
- No Swift toolchain? Install the version CI uses from download.swift.org before writing code, keeping the archive's `usr` folder. Don't use CI as the compiler.

### Tests

- Swift Testing, not XCTest; `Tests/<Module>Tests`.
- `@Suite` describes the situation, `@Test` the outcome, so that
  together they read as a sentence; short method names for filtering.
- `@Test(arguments:)` for multiple cases.
- Protocol-based in-memory fakes, no mocking frameworks; fixed clocks and ID generators.
- No network and no user data; files only in a temporary directory.
- Shared fixtures in a test support target.
- Targeted tests: `make test ARGS="--filter <name>"`.
