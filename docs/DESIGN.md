# Design notes

## Money as integer cents

Floating point cannot represent 0.10 exactly, and totals of many small expenses drift. Amounts are therefore parsed once from text into `int64` cents and only formatted back to text for display. `ParseMoney` rejects negatives and more than two decimals instead of rounding silently.

## Layers

- `model` has no dependencies on the other packages.
- `store` only knows how to move a `model.Data` to and from disk.
- `ledger` owns the rules. The CLI never edits the data slices directly, so every path to the file goes through the same checks.
- `report` is read-only: it takes a ledger and a date and returns a value. This keeps it easy to test with fixed dates.
- `cli` never calls `os.Exit` and receives its writers and a clock as arguments. Tests can therefore run whole commands and fix "today".

## Report rules

- A line is `WARN` at 90% used and `OVER` above 100%.
- The pace alert fires when the percent of budget spent is more than 10 points above the percent of the grant period that has passed. Both end days count as full days.
- Reports use only expenses dated on or before the report date.

## Why a JSON file

The tool targets one finance officer working on one laptop. JSON is readable, diff-able and easy to back up. The cost is no locking; see the limitations in the README.
