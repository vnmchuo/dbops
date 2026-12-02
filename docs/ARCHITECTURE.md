# Technical Architecture — DBOps MVP

## 1. Architectural Principles

- **Simplicity & Stdlib-First**: Small standalone CLI using Go standard library (`flag.FlagSet`, `encoding/json`, `bufio`, `io`, `os`, `context`). Zero external dependencies in MVP.
- **Strict Layer Separation**: CLI argument parsing and exit codes (`cmd/dbops`, `internal/cli`) are completely decoupled from streaming parsing, schema state, validation rules, and rendering.
- **Bounded-Memory Streaming**: Never buffer whole files, complete `INSERT` statements, or complete rows with arbitrary payload sizes.
- **Allowlist & Fail-Closed**: Only explicitly understood `mysqldump` directives are permitted; ambiguous or unsupported constructs prevent `PASS`.
- **No Unnecessary Concurrency**: Single-pass deterministic sequential streaming per file invocation.

## 2. Package Structure

```text
dbops/
├── cmd/
│   └── dbops/
│       └── main.go          # Signal context (SIGINT/SIGTERM) -> cli.Run -> os.Exit
├── internal/
│   ├── cli/                 # flag.FlagSet subcommands (flags before positional file), FD checks, exit codes
│   ├── config/              # Strict JSON rules loader (DisallowUnknownFields), limits, schema_mappings
│   ├── sqldump/             # Bounded streaming lexer, allowlisted DDL/DML/directive parser, tuple streamer
│   ├── schema/              # Database-namespaced (db.table) schema catalog & invalidation
│   ├── validator/           # Inspect & validate engines, accounting metrics, non-vacuous completeness checks
│   └── report/              # Redacted & sanitized Result models, text & JSON formatters
└── testdata/                # Synthetic-only SQL fixtures and JSON rule files
```

## 3. Component Responsibilities & Interfaces

- **`cmd/dbops`**: Creates `signal.NotifyContext`, invokes `cli.Run(ctx, os.Args[1:], os.Stdout, os.Stderr)`, exits with the returned code.
- **`internal/cli`**: Parses subcommands using `flag.FlagSet` (flags required before positional file argument). Opens input file read-only (`os.Open`) and verifies `f.Stat()` reports a regular file on the opened file descriptor before streaming.
- **`internal/config`**: Loads JSON rules (capped by `MaxConfigBytes`), rejects unknown JSON fields and conflicting definitions, validates explicit `schema_mappings` (rejecting duplicate columns or conflicting table definitions), and exposes operational bounds.
- **`internal/sqldump`**: Streaming byte-level tokenizer (`*bufio.Reader`) and state-machine parser emitting lightweight stream events (`HeaderEvent`, `UseDBEvent`, `SQLModeEvent`, `CreateTableEvent`, `DropTableEvent`, `InsertHeaderEvent`, `RowTupleEvent`, `UnsupportedStmtEvent`, `MalformedStmtEvent`, `DumpCompletedMarkerEvent`, `EOFEvent`).
- **`internal/schema`**: Namespaces every table by `(database, table)` using the active `USE` database (or explicit `db.table` qualifier, or default namespace). Supports `DROP TABLE IF EXISTS` invalidation, rejects conflicting re-declarations without prior `DROP`, and prevents accidental cross-database schema merging.
- **`internal/validator`**: Consumes `sqldump` events, applies `config.Rules`, validates row arity and `CompanyID` values tuple-by-tuple, tracks full row/table accounting, continues counting violations beyond `MaxFindings` if parsing remains safe, and evaluates final status without any `--strict=false` bypass.
- **`internal/report`**: Formats inspection and validation reports in human-readable text or stable JSON. Redacts actual tenant identifiers by default, omits raw SQL payloads, and escapes terminal control characters in untrusted filenames/identifiers.

## 4. Data Flow

```mermaid
flowchart LR
    FD["Opened Regular File\n(os.Open + f.Stat)"] --> Lexer["sqldump.Lexer\n(Bounded Read Buffer)"]
    Lexer --> Parser["sqldump.Parser\n(Allowlisted mysqldump Grammar)"]
    Parser -->|"USE / CREATE / DROP"| Schema["schema.Catalog\n(db.table Namespaced)"]
    Parser -->|"RowTupleEvent\n(1 tuple at a time)"| Validator["validator.Engine"]
    Schema -->|"Resolved Col Mapping & Arity"| Validator
    Config["config.Rules\n(JSON + schema_mappings)"] --> Validator
    Validator -->|"Counts + Capped Redacted Findings"| Report["report.Renderer\n(Text / JSON)"]
```

## 5. Supported `mysqldump` Subset & Compatibility

DBOps targets a documented subset of standard **MySQL 8.0 / 8.4 `mysqldump`** single-database or multi-database SQL output produced with default quoting (`BACKTICK`, backslash escapes enabled, no `ANSI_QUOTES`, no `NO_BACKSLASH_ESCAPES`). Compatibility with arbitrary MySQL/MariaDB variants or custom dump tools is **not** assumed.

### 5.1 Explicitly Allowlisted Directives
- `LOCK TABLES ... WRITE;` / `UNLOCK TABLES;`
- `DROP TABLE IF EXISTS <table_ref>;` (invalidates that `database.table` entry in `schema.Catalog`)
- `ALTER TABLE <table_ref> DISABLE KEYS;` / `ALTER TABLE <table_ref> ENABLE KEYS;`
- `USE <db>;` (updates active database namespace in `schema.Catalog`)
- `START TRANSACTION;` / `COMMIT;`
- Allowlisted session `SET` directives and versioned executable comments `/*!40101 ... */` emitted by standard `mysqldump` (e.g., `SET NAMES utf8mb4`, `CHARACTER_SET_CLIENT`, `TIME_ZONE`, `UNIQUE_CHECKS`, `FOREIGN_KEY_CHECKS`, `SQL_MODE` when compatible with default lexer assumptions, `SQL_NOTES`, `AUTOCOMMIT`).
- `-- Dump completed on ...` comment recorded strictly as optional metadata, never proof of completeness or recoverability.

### 5.2 Explicitly Rejected / Fail-Closed Constructs (`INCOMPLETE`, Exit `4`)
- Unknown `/*!...*/` executable comments or unrecognized `SET` directives.
- `SQL_MODE` enabling `ANSI_QUOTES`, `NO_BACKSLASH_ESCAPES`, or unrecognized/ambiguous modes.
- Unsupported character sets or ambiguous multi-byte encodings that affect quote/escape boundaries.
- `CREATE TABLE` containing invisible columns or generated (`GENERATED ALWAYS AS ...`) columns where implicit `INSERT` column ordering cannot be resolved safely.
- Unsupported `INSERT` modifiers/suffixes (`INSERT ... SELECT`, `INSERT ... SET`, `ON DUPLICATE KEY UPDATE`, `REPLACE INTO`), `LOAD DATA INFILE`, arbitrary `ALTER TABLE` schema mutations, `DELIMITER` routines/triggers/views, `PREPARE`/`EXECUTE`.
- `RowTupleEvent` where the `CompanyID` position contains a non-literal expression or row arity mismatches the resolved column mapping.

## 6. Data-Only SQL Dumps

When `CREATE TABLE` is absent from the dump, tenant column positions and expected row arity can be resolved from:
1. Explicit `INSERT INTO tbl (col1, col2, ...) VALUES ...` column lists.
2. Explicit ordered `schema_mappings` in the JSON rules file (namespaced by `database.table`).

If neither exists (and no prior `CREATE TABLE` was parsed for that `database.table`), the validator returns `INCOMPLETE` (`exit 4`). DBOps **never** guesses tenant columns using regex or tenant ID patterns. External `schema_mappings` are user-provided assumptions that DBOps cannot independently verify against the source database.

## 7. Memory Complexity & Resource Limits

Total memory usage is bounded by:
`O(ReadBuffer + MaxTokenBytes + SchemaCatalog(MaxSchemas, MaxTables, MaxColumnsPerTable) + RetainedFindings(MaxFindings))`

It does **not** scale with file size, number of rows, or extended `INSERT` length. Non-tenant column payloads are skipped in the stream without retaining payload bytes in memory.

### Default Safety Limits (Configurable Within Safe Caps)

| Limit | Purpose | Default |
| :--- | :--- | :--- |
| `MaxTokenBytes` | Prevent OOM on runaway/unterminated string literals | `16 MiB` (`16,777,216` bytes) |
| `MaxIdentifierBytes` | Bound table/column/database identifier length | `256` bytes |
| `MaxSchemas` | Bound tracked database namespaces in catalog | `64` |
| `MaxTables` | Bound total tracked `database.table` entries | `4,096` |
| `MaxColumnsPerTable` | Bound column slice allocation per table | `512` |
| `MaxParseDepth` | Bound nested parentheses/expression depth | `32` |
| `MaxFindings` | Cap retained findings slice (counters continue beyond cap) | `100` |
| `MaxConfigBytes` | Bound JSON `--rules` configuration file size | `1 MiB` (`1,048,576` bytes) |

If parsing hits an unrecoverable syntax/limit condition and stops early, the result explicitly marks counts as partial (`partial_counts: true`) and coverage as incomplete (`exit 4` or `1`).

### Context Cancellation
`ctx.Err()` is checked at statement, tuple, and read boundaries. Cancellation stops streaming immediately, marks coverage incomplete (`partial_counts: true`), and returns exit code `1`.

## 8. Validation Result Contract & Exit Code Precedence

### Exit Codes & Deterministic Precedence
1. **Before execution (`2`)**: Invalid CLI syntax, unknown flags, missing required `--company`, invalid `--rules` JSON or conflicting rules -> `ExitUsageError (2)`.
2. **Runtime / I/O (`1`)**: Open/stat failure, non-regular file, read error, context cancelled -> `ExitRuntimeError (1)`.
3. **Tenant violation (`3`)**: At least one confirmed tenant isolation mismatch or disallowed `NULL` -> `ExitValidationFailed (3)`.
4. **Incomplete / unsupported (`4`)**: Empty file, comment/metadata-only, zero tenant-scoped rows validated, all tables exempted, missing schema, row-arity mismatch, unsupported SQL, malformed SQL, or limit exceeded -> `ExitIncomplete (4)`.
5. **Pass (`0`)**: Coverage is complete, at least one tenant-scoped row was validated, and zero violations occurred -> `ExitOK (0)`.

> **Independent Reporting**: When both confirmed tenant violations (`3`) and incomplete coverage (`4`) occur in the same dump, exit code `3` is returned, while **both** violation counts/findings and incomplete coverage reasons are reported independently in text and JSON output.

### Inspection vs. Validation
- `dbops inspect` succeeding (`0`) means the file was readable and structurally inspected (and any unsupported constructs found are reported in inspection output). It **never** implies tenant isolation passed.
- `dbops validate` succeeding (`0`) means tenant isolation checks passed across 100% of encountered statements with complete coverage. It **never** claims source export completeness or database recoverability.

### Required Accounting Fields
Every `validate` result tracks and reports:
- `tables_encountered`, `tenant_scoped_tables`, `exempted_tables`
- `rows_encountered`, `rows_validated`, `rows_exempted`, `rows_unvalidated`
- `confirmed_tenant_violations`, `unsupported_statements`, `malformed_statements`
- `coverage_complete` (`bool`), `partial_counts` (`bool`), `dump_completed_marker_seen` (`bool`, optional metadata)
