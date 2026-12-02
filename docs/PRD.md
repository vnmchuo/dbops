# Product Requirements Document (PRD) — DBOps MVP

## 1. Problem Statement

DevOps engineers and Database Reliability Engineers (DBREs) routinely generate, inspect, and restore tenant-specific MySQL dump files (`mysqldump`) that can exceed system RAM. Manual checks using `grep`, `awk`, or ad-hoc regular expressions fail on multi-megabyte extended `INSERT` statements, escaped string literals, comments, and implicit column ordering, risking undetected cross-tenant (`CompanyID`) data leaks or silent acceptance of truncated/incomplete dumps.

## 2. Project Objectives

1. Provide a standalone, strictly read-only, offline Go CLI (`dbops`) for Linux `amd64` to inspect and validate uncompressed MySQL `mysqldump` files.
2. Process multi-gigabyte SQL files with bounded buffers and bounded state.
3. Perform schema-aware `CompanyID` validation supporting both DDL+data dumps and data-only dumps (with explicit column lists or JSON schema mappings).
4. Enforce fail-closed, non-vacuous validation: never report `PASS` when coverage is incomplete or no tenant-scoped rows were validated.
5. Emit clear text and JSON reports (with default tenant-ID redaction) and deterministic CI/CD exit codes.

## 3. Target Users

- **DevOps / DBRE Engineers**: Automating pre-restore and post-backup validation gates in CI/CD pipelines and operational scripts.
- **Backend / Platform Engineers**: Verifying synthetic or staging MySQL tenant exports before data workflows.

## 4. Functional Requirements

| ID | Requirement | Priority |
| :--- | :--- | :--- |
| FR-1 | `dbops version [--json]` outputs application version, build metadata, and Go version. | Must |
| FR-2 | `dbops inspect [--json] [--rules <path>] <file.sql>` streams dump metadata, `database.table` schemas, statement/row counts, optional `mysqldump` completion marker, and unsupported/malformed findings. | Must |
| FR-3 | `dbops validate --company <ID> [--rules <path>] [--json] <file.sql>` validates `CompanyID` across all tenant-scoped `INSERT` rows. | Must |
| FR-4 | Canonical CLI syntax uses `flag.FlagSet` with all flags placed before the positional `<file.sql>` argument. | Must |
| FR-5 | Resolve tenant column positions via (1) explicit `INSERT` column list, (2) in-stream `CREATE TABLE` namespace-scoped (`database.table`) schema, or (3) explicit JSON `schema_mappings`; validate row arity and reject duplicate/ambiguous columns. | Must |
| FR-6 | Parse extended `INSERT INTO ... VALUES (...),(...);`, escaped literals, backtick identifiers, `NULL`s, multi-line statements, and allowlisted `mysqldump` directives (`LOCK/UNLOCK TABLES`, `DROP TABLE IF EXISTS`, `ALTER TABLE ... DISABLE/ENABLE KEYS`, allowlisted `SET` and `/*!...*/`). | Must |
| FR-7 | Reject or fail closed (`INCOMPLETE`, exit `4`) on unknown executable comments, unsupported SQL modes (`ANSI_QUOTES`, `NO_BACKSLASH_ESCAPES`, unknown modes), unsupported `INSERT` suffixes (`ON DUPLICATE KEY UPDATE`), unsafe implicit ordering (invisible/generated columns), empty/comment-only/all-exempt files, and zero validated tenant rows. | Must |
| FR-8 | Load JSON rules via `encoding/json` (`DisallowUnknownFields`), supporting explicit `exempt_tables`, tenant column configuration, `schema_mappings`, and resource bounds; reject unknown fields and conflicting rules (`exit 2`). | Must |
| FR-9 | Track and report full accounting metrics (tables encountered, tenant-scoped, exempted; rows encountered, validated, exempted, unvalidated; confirmed violations; unsupported/malformed counts; coverage completeness). | Must |
| FR-10 | Redact actual tenant identifiers by default in logs/reports, sanitize untrusted strings against terminal control characters, and avoid exposing raw SQL payloads in error messages. | Must |
| FR-11 | Return deterministic exit codes: `0` (pass), `1` (runtime/I/O), `2` (CLI/config), `3` (confirmed tenant violation), `4` (incomplete/unsupported coverage). | Must |

## 5. Non-Functional Requirements

- **Bounded Memory**: Stream without loading entire files, complete `INSERT` statements, or complete rows of arbitrary payload sizes. Bound token size, identifier size, schema/table/column counts, parse depth, retained findings, and config file size.
- **Preliminary Performance Targets** *(goals to benchmark in Milestone 5, not proven guarantees)*: RSS `< 64 MiB` under default limits, `~100 MB/s` throughput on suitable NVMe Linux hardware, and successful streaming of `>= 2 GiB` synthetic dumps.
- **Security**: Read-only FD (`os.Open` + `f.Stat()` regular-file verification), offline, zero SQL execution, zero network/telemetry, synthetic test data only.
- **Reliability**: Graceful `context.Context` cancellation; strict fail-closed semantics with no `--strict=false` bypass.

## 6. MVP Boundaries

### In Scope
- Uncompressed regular MySQL `mysqldump` SQL files (`inspect`, `validate`, `version`).
- Schema-aware `CompanyID` tenant validation and explicit JSON rules.
- Text and JSON reports with exit codes `0`–`4`.

### Out of Scope (Post-MVP)
- Native `.sql.gz` decompression and `stdin` streaming.
- `BranchID` and general multi-column policy validation.
- YAML rule configuration.
- `UPDATE`/`DELETE` review and verification `SELECT` query generation.
- Backup/restore execution, live MySQL connections, Web UI, REST API, PostgreSQL, Redis, Kubernetes, microservices, AI/LLM integration.

## 7. Explicit Scope & Limitation Distinctions

DBOps distinguishes four separate properties and **never equates tenant pass with recoverability**:
1. **Tenant Isolation Verification** *(MVP Core)*: Covered rows in tenant-scoped tables match the expected `CompanyID`.
2. **Structural Dump Checks** *(MVP Partial)*: Balanced statements, clean `EOF`, and absence of unsupported/malformed constructs in the scanned file.
3. **Source Database Export Completeness** *(Not Verifiable Statically)*: Whether `mysqldump` exported all intended rows from the source DB (or whether user-supplied `schema_mappings` match the source DB).
4. **Actual Database Recoverability** *(Out of Scope)*: Whether MySQL can cleanly replay the dump (FK order, triggers, views, strict mode overflows, charset compatibility, privileges, disk space).

## 8. Success Criteria

1. Detects injected cross-tenant `CompanyID` leaks across single-row, extended, implicit-column, explicit-column, data-only (mapped), escaped, and multi-line `INSERT`s.
2. Never returns `0` (`PASS`) on empty, comment-only, all-exempt, truncated, or unsupported dumps.
3. Verifies bounded RSS and baseline throughput on a `>= 2 GiB` synthetic SQL dump in Milestone 5.
4. Passes unit, integration, `-race`, and regression tests using synthetic data only.
