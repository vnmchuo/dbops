# Testing Strategy — DBOps MVP

All tests, fixtures, benchmarks, and examples use **synthetic data only**. Real corporate dumps, customer IDs, or production schemas must never be used or committed.

## 1. Unit & Regression Test Matrix

Unit and integration tests must explicitly cover these required regression scenarios:
1. Standard `mysqldump` versioned executable comments (`/*!40101 ... */` allowlisted directives).
2. `ALTER TABLE ... DISABLE KEYS` and `ALTER TABLE ... ENABLE KEYS` handling.
3. Unknown executable comments (`/*!99999 ... */`) triggering `INCOMPLETE` (`exit 4`).
4. Data-only dumps **with** explicit `INSERT` column lists or JSON `schema_mappings` (`PASS`/`FAIL_TENANT`), and **without** any mapping (`INCOMPLETE`, `exit 4`).
5. Empty files (`0` bytes) and comment-only / metadata-only files (must return `INCOMPLETE`, never `PASS`).
6. Exempt-only dumps where all encountered tables are in `exempt_tables` (must return `INCOMPLETE`, never `PASS`).
7. Duplicate or ambiguous column definitions in `CREATE TABLE` or `schema_mappings` (rejected / fail-closed).
8. Incorrect row arity (fewer or more tuple values than resolved column mapping -> `INCOMPLETE`, `exit 4`).
9. Database namespace collisions (`db_a.orders` vs `db_b.orders` via `USE` or qualified names — must remain isolated).
10. Schema invalidation after `DROP TABLE IF EXISTS` (subsequent unmapped `INSERT` must fail closed as `INCOMPLETE`).
11. Unsupported `INSERT` suffixes and modifiers (e.g., `ON DUPLICATE KEY UPDATE`, `INSERT ... SELECT`, `REPLACE INTO`).
12. Unknown or unsupported SQL modes (`ANSI_QUOTES`, `NO_BACKSLASH_ESCAPES`, unrecognized `SQL_MODE` values).
13. Truncation at statement boundaries, mid-string, mid-tuple, and mid-DDL.
14. Findings limit behavior (`MaxFindings` cap stops retaining slice items while total violation counters remain accurate; early stop marks `partial_counts: true`).
15. Resource limit violations (`MaxTokenBytes`, `MaxIdentifierBytes`, `MaxTables`, `MaxColumnsPerTable`, `MaxParseDepth`, `MaxConfigBytes`).
16. Tenant identifier redaction in default logs/reports and terminal control-character sanitization.

## 2. Integration Tests
- Exercise `cli.Run()` end-to-end against synthetic fixtures in `testdata/`:
  - Verify canonical flag-before-file ordering and reject interspersed or unknown flags (`exit 2`).
  - Verify non-regular files (directories, FIFOs) fail via `f.Stat()` check (`exit 1`).
  - Verify exit code precedence (`3` returned when both tenant violation and incomplete coverage exist, while both are reported independently).
  - Verify `context.Context` cancellation stops streaming cleanly (`exit 1`, `partial_counts: true`).

## 3. Fuzz Testing & Semantic Properties
- Native Go `testing.F` targets (`FuzzLexer`, `FuzzStreamParser`):
  - **Safety**: Zero panics, zero infinite loops, bounded memory per token on arbitrary bytes.
  - **Semantic Invariants**: Malformed, truncated, empty, or corrupted inputs injected into `FuzzStreamParser` must **never** return `PASS` (`exit 0`).
- Note: Fuzz testing increases confidence against parser crashes and invariant violations, **but does not prove the absence of all parser defects**.

## 4. Performance Benchmarks & Large-File Verification
- `BenchmarkValidateStream` (`go test -bench=. -benchmem`): Measure throughput (`MB/s`), cumulative allocations (`B/op`, `allocs/op`), and peak live heap separately.
- `//go:build largefile` (`>= 2 GiB` synthetic SQL stream): Measure actual process RSS (e.g., `/proc/self/status` `VmHWM` / `ru_maxrss`) separately from Go heap statistics, and record hardware, Go version, fixture profile, and methodology.

## 5. Verification Separation Policy
Unit tests, race detection, active fuzzing, and benchmarks are distinct verification activities:
- `go test ./...` — runs unit and integration tests (and seed corpus checks only, **not** active fuzzing or benchmarks).
- `go test -race ./...` — checks data races on unit/integration tests; it does **not** run active fuzz campaigns or benchmarks.
- `go test -fuzz=FuzzStreamParser -fuzztime=30s ./internal/sqldump` — runs active fuzzing separately.
- `go test -bench=. -benchmem ./internal/sqldump ./internal/validator` — runs benchmarks separately.
