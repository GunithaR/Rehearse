# ADR-003: Generate fake data and never copy real rows

Status: Accepted
Date: 2027-01-01

## Context

Table size and the shape of the data affect how long a migration takes. Real production data would be the most realistic, but it contains private customer information. Rehearse also needs to run in public CI, where logs and files may be visible to anyone.

## Decision

Generate all rows from the schema, plus row counts and value patterns. These patterns come from a config file or from an export of `pg_stats`, the Postgres view that describes the data in each column.

`pg_stats` can itself contain real values. For example, `most_common_vals` and `histogram_bounds` may hold customer names or emails. The export must leave out every column that holds actual values and keep only numbers, such as the share of nulls, the number of distinct values and the average width.

## Alternatives considered

- **Copy production:** the most realistic, but it puts customer data in a less secure place.
- **Copy and anonymise production:** more realistic than fake data, but one missed column leaks private data, and it still needs production access.
- **Simple random data:** easy to build, but real data is uneven. For example, a few customers may have most of the orders.

## Consequences

- Teams can use the tool without giving it access to customer rows.
- The same random seed produces the same data, so runs are easier to compare.
- Fake data won't match production exactly, so timings may differ. The docs must list what is not modelled.
- Leaving real values out of the export loses some detail about how the data is spread.
- Table and column names still appear in the schema, and a team may consider those private.
