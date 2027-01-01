# ADR-004: Use rules first, then AI, and verify every AI suggestion

Status: Accepted
Date: 2027-01-01

## Context

When a migration fails, the user wants to know how to fix it. Many fixes are well known, such as adding `CONCURRENTLY` to `CREATE INDEX`. Others need the migration to be rewritten.

AI can suggest a rewrite, but it can also be wrong while sounding confident.

## Decision

1. Fixed rules give advice first.
2. The AI then proposes one safer migration.
3. The engine runs that migration with the same data, traffic and limits as the original.
4. The suggestion is shown only if it finishes successfully, produces the same final schema as the original, and measurably reduces the blocked time.

The AI never connects to the database. It only returns SQL, which the engine runs in the temporary test database.

## Alternatives considered

- **AI only:** covers more cases, but gives different answers each time and proves nothing.
- **Rules only:** predictable and simple, but can't rewrite less common migrations.
- **Show AI suggestions with a warning:** less work, but users may copy unsafe SQL anyway.

## Consequences

- Users see a before and after measurement, not just the AI's opinion.
- The tool is still useful without AI.
- Each suggestion needs another full run, so it takes longer.
- Sometimes no suggestion will pass, and the report must say so.
- "Verified" means better under the tested conditions. It doesn't prove the migration is safe in production, so a person must still review it.
