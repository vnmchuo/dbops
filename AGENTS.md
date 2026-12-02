# AGENTS.md — Engineering & Coding Agent Guidelines for DBOps

This document defines mandatory engineering standards, architectural boundaries, and safety rules for contributors and AI coding agents working in this repository.

## Project Overview

DBOps is a small, reliable, strictly read-only Golang CLI (`module dbops`) for streaming inspection and `CompanyID` tenant validation of regular, uncompressed MySQL `mysqldump` SQL files.

## Toolchain & Dependency Policy

- **Language**: Go (minimum `go 1.27.0`, target toolchain `go1.27.4`).
- **Platform**: Linux (`amd64` primary).
- **Standard Library First**: Use Go stdlib (`flag.FlagSet`, `encoding/json`, `bufio`, `io`, `os`, `context`, `testing`). Do not introduce Cobra, YAML libraries, or external SQL AST parsers without explicit approval.
- **Host Environment**: Never automatically modify or upgrade the host Go installation.

## Engineering & Architectural Rules

1. **CLI / Business Logic Separation**:
   - `cmd/dbops/main.go` handles OS signals (`SIGINT`/`SIGTERM`), calls `internal/cli`, and calls `os.Exit`.
   - `internal/cli` uses standard `flag.FlagSet` (flags before positional file argument; no custom interspersed flag parsing) and maps results/errors to exit codes.
   - Core packages (`config`, `sqldump`, `schema`, `validator`, `report`) must never import `internal/cli` or call `os.Exit`.
2. **Bounded-Memory Streaming**:
   - Never call `io.ReadAll` on dump files, never accumulate full `INSERT` statements, and never buffer complete rows containing arbitrary payload sizes.
   - Enforce explicit bounds for token size, identifier size, schema/table counts, columns per table, parse depth, retained findings, and configuration file size.
3. **Allowlist-Based `mysqldump` Parsing**:
   - Do not use regex as the SQL parser or column inference mechanism.
   - Do not treat arbitrary `SET` statements or `/*!...*/` executable comments as harmless; explicitly allowlist understood directives and fail closed on unknown or bypassing constructs.
4. **Fail-Closed & Anti-Vacuous Validation**:
   - Never add a `--strict=false` flag or warning-suppression mode that allows `PASS` (`0`) when checks are incomplete, files are empty/metadata-only, no tenant-scoped rows were validated, or all tables were exempted.
5. **Simplicity & Maintainability**:
   - Avoid premature optimization, unnecessary concurrency, and generic policy engines. Keep interfaces small and focused.
6. **Context Cancellation**:
   - Stream operations must accept `context.Context` and abort promptly on cancellation with incomplete coverage and exit code `1`.

## Security & Sensitive Data Rules

- Strictly read-only (`os.Open` + `f.Stat()` regular-file check on the opened descriptor).
- Never execute SQL, connect to databases, make network requests, or emit telemetry.
- Use **synthetic data only** in tests, fixtures, benchmarks, and docs; never access, commit, or reference real corporate dumps, credentials, or customer IDs.
- Redact actual tenant identifiers by default in logs and reports; never print raw SQL payloads in error messages; sanitize untrusted filenames and identifiers against terminal control characters.

## Verification Discipline

- Run `go vet ./...`, `go test ./...`, and `go test -race ./...` for code verification.
- Run active fuzzing (`go test -fuzz=...`) and benchmarks (`go test -bench=...`) as separate activities—never claim `go test -race` executes fuzz campaigns or benchmarks, and never claim fuzzing proves the absence of all defects.
