# Swift

Shared, and managed by frip: don't edit this file here.

### Tests

- Swift Testing, not XCTest; `Tests/<Module>Tests`.
- `@Suite` describes the situation, `@Test` the outcome;
  short method names for filtering.
- Protocol-based in-memory fakes; inject clocks and ID generators.
- Targeted tests: `swift test --filter <name>`.
