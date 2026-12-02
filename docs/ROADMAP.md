# Development Roadmap — DBOps MVP

Implementation progresses in small, independently testable milestones. Application code and `go.mod`/`main.go` updates do not begin until Milestone 1 is explicitly authorized.

## Milestone 1: Project Skeleton, CLI Router & `version` — **Completed**
- **Objective**: Establish Go package layout, configure `go.mod` (`go 1.27.0`, `toolchain go1.27.4`), replace placeholder `main.go` (removing `OpenLedger` references), and implement `dbops version`.
- **Scope**: `cmd/dbops/main.go`, `internal/cli` (`flag.FlagSet` routing with flags before positional argument), `internal/report` (version output), exit code constants (`0`–`4`).
- **Deliverables**: Runnable `dbops version` and `dbops version --json`, CLI unit tests and binary verification for exit codes `0` and `2` and canonical flag ordering.
- **Acceptance Criteria**: `go build ./cmd/dbops`, `go vet ./...`, and `go test -race ./...` pass; `main.go` no longer references `OpenLedger`; host Go installation is untouched.
- **Dependencies**: Phase 00 approval.
- **Risks**: Low; keep `cli.Run` separated from `os.Exit` and enforce `flag.FlagSet` standard ordering cleanly.

## Milestone 2: Bounded Streaming MySQL Lexer & Safety Limits
- **Objective**: Build the streaming byte-level MySQL tokenizer with explicit resource limits and control-character sanitization.
- **Scope**: `internal/sqldump` lexer (`bufio.Reader`, line/column/offset tracking, strings, backslash & doubled-quote escapes, backticks, comments, `MaxTokenBytes`, `MaxIdentifierBytes`, `MaxParseDepth`, `context.Context` checks).
- **Deliverables**: Streaming `Lexer`, unit tests for MySQL lexical forms and limit violations, `FuzzLexer`.
- **Acceptance Criteria**: Rejects oversized tokens/identifiers cleanly without unbounded memory; passes unit tests and `-race`.
- **Dependencies**: Milestone 1.
- **Risks**: Subtle lexical rules (`--` whitespace requirement, `/*!...*/` conditional comment boundaries, backslash escapes).

## Milestone 3: Schema Catalog, Allowlisted `mysqldump` Parser & `inspect`
- **Objective**: Implement `database.table` schema tracking, allowlisted `mysqldump` statement/tuple streaming, `DROP TABLE` invalidation, and `dbops inspect`.
- **Scope**: `internal/schema`, `internal/sqldump` parser (`USE`, `CREATE TABLE`, `DROP TABLE IF EXISTS`, `LOCK/UNLOCK TABLES`, `ALTER TABLE ... DISABLE/ENABLE KEYS`, allowlisted `SET`/`/*!...*/`, extended `INSERT` tuple streaming), `inspect` mode in `internal/validator` & `internal/report`.
- **Deliverables**: Working `dbops inspect [--json] <file.sql>`, synthetic fixtures covering allowlisted and rejected directives, integration tests.
- **Acceptance Criteria**: Namespaces schemas by `database.table`, invalidates schemas on `DROP TABLE`, rejects `ANSI_QUOTES`/`NO_BACKSLASH_ESCAPES`/unknown directives/unsafe invisible or generated columns, and detects `ON DUPLICATE KEY UPDATE` and truncation.
- **Dependencies**: Milestone 2.
- **Risks**: `CREATE TABLE` inline constraint/column parsing edge cases — mitigate by failing closed on ambiguous column definitions.

## Milestone 4: Rules Config, Non-Vacuous Tenant Engine & `validate`
- **Objective**: Implement strict JSON rule loading (`DisallowUnknownFields`, `schema_mappings`, `exempt_tables`), non-vacuous `CompanyID` validation, redacted reporting, and `dbops validate`.
- **Scope**: `internal/config`, `internal/validator` (data-only support, arity checking, anti-vacuous-pass rules, full accounting, exit code precedence `1`/`2`/`3`/`4`), `internal/report` (default tenant-ID redaction, control-char escaping).
- **Deliverables**: Working `dbops validate --company <ID> [--rules <path>] [--json] <file.sql>`, full regression suite for leaks, vacuous inputs, data-only dumps, and redaction.
- **Acceptance Criteria**: Never returns `0` on empty/comment-only/all-exempt/zero-row dumps; reports violations and incomplete coverage independently; redacts tenant IDs by default.
- **Dependencies**: Milestone 3.
- **Risks**: Ensuring zero bypass paths exist between explicit rules, data-only mappings, and fail-closed defaults.

## Milestone 5: Hardening, Fuzzing, Benchmarks & Multi-GB Verification
- **Objective**: Measure baseline throughput and peak process RSS, verify bounded memory on `>= 2 GiB` synthetic dumps, and exercise semantic fuzz properties.
- **Scope**: `FuzzStreamParser` (with semantic never-`PASS` properties), `BenchmarkValidateStream`, `//go:build largefile` 2 GiB+ synthetic stream test measuring actual OS RSS separately from Go heap stats.
- **Deliverables**: Recorded benchmark baseline (hardware, Go version, fixture profile, methodology, throughput, peak RSS), regression corpus, passing multi-GB verification.
- **Acceptance Criteria**: Preliminary engineering targets evaluated honestly (`< 64 MiB` RSS, `~100 MB/s` throughput on NVMe Linux, `>= 2 GiB` streaming); zero fabricated metrics; zero crashes on fuzz runs.
- **Dependencies**: Milestone 4.
- **Risks**: Unexpected per-tuple allocations — inspect with `go test -benchmem` and `pprof` without sacrificing code clarity.
