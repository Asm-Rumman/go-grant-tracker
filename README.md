# go-grant-tracker

A command-line grant budget tracker written in Go (standard library only). It records grants with approved budget lines, logs expenses against them, and prints a budget-versus-actual report with overspend, near-limit and spending-pace alerts.

> A learning project written for a portfolio. The sample data in `examples/` is invented. It is not accounting software and has not been used by any organisation.

## Problem it solves

Small NGO teams often track donor grants in a spreadsheet that gets copied around and slowly breaks. The questions are always the same: how much is left in each budget line, are we spending faster than the calendar, and which category is about to go over? This tool answers those from one small JSON file.

## Features

- Grants with a donor, a period (start and end date) and any number of budget lines
- Expenses checked on entry: the grant must exist, the category must be in the budget, the date must fall inside the grant period, and the amount must be positive
- Money kept in whole cents, so totals never drift
- Report per grant with budget, spent, remaining, percent used and a status per line (`OK`, `WARN` at 90% or more, `OVER`)
- Alerts for overspent lines, lines close to their limit, spending that runs more than 10 points ahead of the calendar, a grant that has not started, and a grant that ended with money unspent
- Reports can be rerun for a past date with `--as-of`
- CSV export of a grant's expenses
- Atomic saves (temporary file, then rename), so a crash cannot leave a half-written data file

## Tech stack

- Go 1.21 or newer, standard library only (no third-party modules)
- JSON file for storage
- `go test` for the test suite

## Project structure

<pre>
go-grant-tracker/
  cmd/granttracker/main.go     entry point, only wires os.Args to the cli package
  internal/
    model/                     data types, money and date parsing
    store/                     load and save the JSON file
    ledger/                    business rules for adding grants and expenses
    report/                    budget-versus-actual summary, text and CSV output
    cli/                       command parsing and command handlers
  examples/sample-data.json    invented sample grant with eight expenses
  docs/USAGE.md                command reference with examples
  docs/DESIGN.md               design notes and decisions
  Makefile                     build, test, vet and demo targets
</pre>

## Setup

You need Go 1.21 or newer.

<pre>
git clone https://github.com/Asm-Rumman/go-grant-tracker.git
cd go-grant-tracker
go build -o bin/granttracker ./cmd/granttracker
</pre>

On Windows the binary is `bin\granttracker.exe` if you add `.exe` to the output name.

## Usage

The data file defaults to `grants.json` in the current folder. Use `--data FILE` before the command to choose another one.

<pre>
# 1. create a grant with its budget lines
bin/granttracker grant add --id G-2026-01 --donor "Example Foundation" \
  --title "Community Health Outreach" --start 2026-01-01 --end 2026-12-31 \
  --budget "Personnel=6000,Supplies=2500,Travel=1200,Training=800"

# 2. record expenses
bin/granttracker expense add --grant G-2026-01 --category Travel \
  --date 2026-03-15 --amount 450.00 --note "Field visits"

# 3. see where you stand
bin/granttracker report --grant G-2026-01

# 4. export the ledger
bin/granttracker export --grant G-2026-01 --out expenses.csv
</pre>

Try the bundled sample data (read-only):

<pre>
bin/granttracker --data examples/sample-data.json report --grant G-2026-01 --as-of 2026-07-01
</pre>

Example output:

<pre>
Grant G-2026-01: Community Health Outreach
Donor: Example Foundation
As of 2026-07-01 | 49.9% of period elapsed | 183 days left

Category                   Budget        Spent    Remaining    Used  Status
Personnel                 6000.00      3000.00      3000.00   50.0%  OK
Supplies                  2500.00      2320.00       180.00   92.8%  WARN
Travel                    1200.00      1280.00       -80.00  106.7%  OVER
Training                   800.00       300.00       500.00   37.5%  OK
TOTAL                    10500.00      6900.00      3600.00   65.7%

Alerts:
  - Supplies has used 92.8% of its budget
  - Travel is overspent by 80.00
  - spending is ahead of schedule: 65.7% spent but only 49.9% of the period has passed
</pre>

Errors are printed to standard error as `error: ...` and the exit code is 1 (invalid input) or 2 (wrong command line). The full command reference is in [docs/USAGE.md](docs/USAGE.md).

## Running the tests

<pre>
go test ./...
go vet ./...
</pre>

The suite has 29 tests across the model, store, ledger, report and cli packages. The cli tests run whole command lines in-process against a temporary data file, so they cover the same paths a user does. Statement coverage is about 70 to 100 percent per package; `cmd/granttracker` has no tests because it only calls `cli.Run`.

## Limitations and next steps

- One currency per data file and no currency conversion; amounts are plain numbers
- No way yet to edit or delete a grant or an expense (fix the JSON file by hand, or add a command)
- No multi-user locking: two people saving at the same moment would overwrite each other
- Budget amounts in `--budget` cannot use thousands separators, because the comma separates lines
- Possible next steps: `expense delete`, budget revisions with a history, a per-month spending table, and an HTML report

## License

MIT, see the LICENSE file.

Copyright (c) 2026 Abu Sayed Md. Rumman. Permission is granted to use, copy, modify and distribute this software, provided this notice is kept. The software is provided "as is", without warranty of any kind.
