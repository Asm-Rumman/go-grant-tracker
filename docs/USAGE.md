# Command reference

All commands accept the global option `--data FILE` (default `grants.json`). It must come before the command name.

Dates are written `YYYY-MM-DD`. Amounts are plain decimals with at most two decimals (`1250`, `1250.5`, `1,250.50` for `--amount`).

## grant add

<pre>
granttracker grant add --id ID --title TEXT --start DATE --end DATE --budget "Cat=Amount,Cat=Amount" [--donor TEXT]
</pre>

Creates a grant. Rules: the ID is unique (case-insensitive), the end date is not before the start date, there is at least one budget line, category names are unique inside the grant and every amount is above zero.

## grant list

Prints one row per grant with its period and total budget.

## expense add

<pre>
granttracker expense add --grant ID --category NAME --date DATE --amount N [--note TEXT]
</pre>

The category is matched without regard to case and stored in the spelling used in the budget. The date must lie inside the grant period. Nothing is saved when any check fails, and the expense number is not used up.

## expense list

<pre>
granttracker expense list --grant ID
</pre>

Lists a grant's expenses ordered by date.

## report

<pre>
granttracker report --grant ID [--as-of DATE]
</pre>

Prints the budget-versus-actual table. Without `--as-of` today's date is used. Expenses dated after the report date are left out, so you can reproduce an earlier month-end.

Status per line: `OK`, `WARN` (90% or more used) and `OVER` (spent more than budget).

## export

<pre>
granttracker export --grant ID [--out FILE]
</pre>

Writes the grant's expenses as CSV with the columns `expense_id, grant_id, date, category, amount, note`. Without `--out` the CSV goes to standard output, which is handy for piping.

## Exit codes

| Code | Meaning |
|------|---------|
| 0 | success |
| 1 | the input was understood but invalid (unknown grant, bad date, rule violated, unreadable data file) |
| 2 | the command line itself was wrong (unknown command or option) |
