# ADR-002: Report measured numbers, and label every estimate as a range

Status: Accepted
Date: 2027-01-01

## Context

Rehearse tells a team how long a migration would block their users. They may merge or reject a pull request because of that number.

CI machines are too small for a full-size table, so some results must be estimated from smaller runs. If a guess looks like a measurement, people will trust it too much.

## Decision

- A number is called "measured" only if it was recorded during a run.
- Anything calculated for a larger table is called "estimated" and shown as a range, such as 2–6 seconds.
- Time spent **holding** a lock can be estimated for larger tables, because some migrations do more work when there are more rows.
- Time spent **waiting** for a lock is never scaled. It depends on which other transactions are open, not on table size. It is reported with its condition, such as "if a 30-second report is running".
- Pass or fail uses the top of the range at the target size.
- If an operation can't be estimated, the report says so.

## Alternatives considered

- **One estimated number:** easier to read, but it hides the uncertainty.
- **Measured numbers only:** fully honest, but a small run alone doesn't answer how the migration behaves on a large table.
- **Always run at full size:** the most accurate option, but too slow and too large for normal CI runs.

## Consequences

- Readers can tell what was measured and what was estimated.
- Using the top of the range will sometimes fail a migration that would have been fine. A false warning is better than a wrong pass.
- The estimates must be checked against a real full-size run, and the error published in the README.
- Even measured numbers only describe the test conditions, so every report must state the data size, traffic and slow report length.
