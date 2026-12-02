I'm learning go this time. AoC 2026.

## Commands

Run a day against its puzzle input:

```bash
go run ./cmd/day01 < inputs/day01.txt
```

Run every day's tests:

```bash
go test ./...
```

Run one day's tests:

```bash
go test ./cmd/day01
```

Scaffold a new day from the template:

```bash
go run ./cmd/newday 3
```

That creates `cmd/day03` from `cmd/newday/_template`. Add the puzzle input at
`inputs/day03.txt` (inputs are gitignored).

## Layout

Each day lives in `cmd/dayNN` with a `solve` function that takes the raw input
and returns both part answers. `internal/aoc` handles reading stdin and printing
the results.
