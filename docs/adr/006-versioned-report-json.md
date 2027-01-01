# ADR-006: Use a versioned report.json between the engine and the viewer

Status: Accepted
Date: 2027-01-01

## Context

The engine is written in Go and the viewer in Next.js. The terminal summary, pull request comment and website all need the same results. The engine and website will also be released at different times, so a new website must still open old reports.

## Decision

The engine writes each run to one file, `report.json`. This file is the contract between the engine and everything that displays results.

- Every report has a `version` field.
- Adding an optional field doesn't change the version.
- Removing a field, renaming it or changing its meaning increases the version.
- The viewer checks the version first. It supports older versions and shows a clear message for versions it doesn't know.

## Alternatives considered

- **An API between the engine and website:** supports live updates, but needs a server, which ADR-005 rules out.
- **A database file such as SQLite:** good for large results, but harder to read by eye and to open in a browser.
- **JSON without a version:** simpler at first, but a later change could break old reports without a clear error.

## Consequences

- The engine and viewer can be built and tested separately, using saved example reports.
- Reports are easy to read, share and attach to a CI run.
- Supporting old versions adds work to the viewer.
- The Go and TypeScript definitions can drift apart, so tests should check that the viewer opens reports made by the engine.
- A sample every 100 ms can make long runs produce large files, so file size must be watched.
