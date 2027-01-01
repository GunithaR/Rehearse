# ADR-007: Reuse an existing linter for static lock rules

Status: Accepted
Date: 2027-01-01

## Context

A linter reads migration SQL without running it and warns about risky patterns. Free tools such as Squawk already do this for Postgres.

Rehearse does something different: it runs the migration under traffic and measures who gets blocked. It still needs basic rule hints, as described in ADR-004.

## Decision

Use an existing linter for static lock rules where possible. Write a rule in Rehearse only when it depends on the run's results or the linter doesn't cover it.

The linter will be chosen in week 4, after checking its licence, its output format and how it can be shipped with a Go tool. It will sit behind a small interface so it can be replaced.

## Alternatives considered

- **Write all the rules:** gives full control, but repeats work others have already done and tested.
- **No static rules:** less to build, but users would see a problem without simple advice on fixing it.

## Consequences

- More time goes into the new parts: data, traffic, measurement and replay.
- Users benefit from rules that other people already maintain.
- Rehearse depends on another project's releases, bugs and licence.
- The linter may be a separate program. That could weaken the "download one file" benefit in ADR-001, so packaging is part of the choice.
- A linter warning and a measured result may disagree. The report must show which is which, and the measured result decides pass or fail.
