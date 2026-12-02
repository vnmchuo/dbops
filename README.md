# DBOps — Database Operations and Safety Toolkit

DBOps is a lightweight, strictly read-only, offline Golang CLI for inspecting and validating MySQL `mysqldump` SQL files before database operations and restores.

> **Project Status**: Phase 00 (Specification & Architecture). Application implementation follows the milestones in [docs/ROADMAP.md](docs/ROADMAP.md).

## Why DBOps?

Handling multi-gigabyte MySQL SQL dumps in multi-tenant environments introduces serious operational risks:
- Extended `INSERT` statements can pack thousands of rows onto multi-megabyte lines.
- Cross-tenant data leaks (`CompanyID` mismatches) cannot be reliably detected with `grep`, `awk`, or naive regular expressions.
- Truncated dumps, unsupported SQL constructs, or implicit column ordering can silently mask missing tenant checks and create false confidence.

DBOps streams uncompressed MySQL dump files using bounded memory, tracks `database.table` schemas from `CREATE TABLE` (or explicit JSON schema mappings for data-only dumps), checks every tenant-scoped `INSERT` tuple, and fails closed whenever coverage is incomplete.

## MVP Scope & Canonical CLI Syntax

The initial MVP targets regular, uncompressed MySQL `mysqldump` SQL files (gzip and stdin are deferred post-MVP) using Go's standard `flag.FlagSet`. **Flags must precede the positional file argument:**

```bash
dbops version
dbops version --json
dbops inspect --json backup.sql
dbops validate --company TENANT001 backup.sql
dbops validate --company TENANT001 --rules rules.json --json backup.sql
```

### Exit Codes

| Exit Code | Meaning |
| :--- | :--- |
| `0` | Validation or inspection completed successfully (`PASS`) |
| `1` | Runtime or I/O error (including unreadable files or context cancellation) |
| `2` | Invalid CLI arguments, flags, or rule configuration |
| `3` | Confirmed tenant isolation violation |
| `4` | Incomplete or unsupported validation coverage (fail-closed) |

## Security & Operational Guarantees

- **Strictly Read-Only & Offline**: Never executes SQL statements, modifies input files, opens network connections, collects telemetry, or reads database credentials.
- **Fail-Closed Validation**: Never returns `0` (`PASS`) on empty files, comment-only files, all-exempt dumps, missing schemas, or unsupported SQL constructs.
- **Redacted & Sanitized Output**: Tenant identifiers are redacted by default in logs and reports; raw SQL payloads are never exposed in errors; untrusted identifiers and filenames are sanitized against terminal control characters.
- **Explicit Scope Boundaries**: Passing tenant validation confirms tenant isolation across covered statements—it does **not** prove source export completeness or actual MySQL database recoverability.

## Documentation

- [Product Requirements (PRD)](docs/PRD.md)
- [Technical Architecture](docs/ARCHITECTURE.md)
- [Development Roadmap](docs/ROADMAP.md)
- [Testing Strategy](docs/TESTING.md)
- [Security Model](docs/SECURITY.md)
- [Agent & Contributor Guidelines](AGENTS.md)

## Requirements

- Linux (`amd64` primary target)
- Go `1.27.0+` (toolchain `go1.27.4`)
