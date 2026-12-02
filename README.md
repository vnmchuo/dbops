# DBOps — Database Operations and Safety Toolkit

DBOps is a lightweight, strictly read-only, offline Golang CLI for inspecting and validating MySQL `mysqldump` SQL files before database operations and restores.

> **Project Status**: Milestone 1 Complete (CLI Foundation & `version` implemented). See [docs/ROADMAP.md](docs/ROADMAP.md) for upcoming milestones.

## Why DBOps?

Handling multi-gigabyte MySQL SQL dumps in multi-tenant environments introduces serious operational risks:
- Extended `INSERT` statements can pack thousands of rows onto multi-megabyte lines.
- Cross-tenant data leaks (`CompanyID` mismatches) cannot be reliably detected with `grep`, `awk`, or naive regular expressions.
- Truncated dumps, unsupported SQL constructs, or implicit column ordering can silently mask missing tenant checks and create false confidence.

The planned MVP design targets streaming uncompressed MySQL dump files using bounded buffers, tracking `database.table` schemas from `CREATE TABLE` (or explicit JSON schema mappings for data-only dumps), checking tenant-scoped `INSERT` tuples, and failing closed when coverage is incomplete. At Milestone 1, only the CLI skeleton, exit code contract, help output, and `version` command are implemented.

## Build & Run

Build the CLI locally using Go 1.27.4 (`GOTOOLCHAIN=local`):

```bash
GOTOOLCHAIN=local go build -o bin/dbops ./cmd/dbops
```

Override the version string at build time via `-ldflags`:

```bash
GOTOOLCHAIN=local go build -ldflags "-X dbops/internal/report.Version=0.1.0" -o bin/dbops ./cmd/dbops
```

## Implemented vs. Planned Commands

The CLI uses Go's standard `flag.FlagSet`. **Flags must precede any positional file argument:**

### Implemented (Milestone 1)

```bash
./bin/dbops --help
./bin/dbops help
./bin/dbops version
./bin/dbops version --help
./bin/dbops version --json
```

Example text output (`dbops version`):

```text
DBOps 0.1.0-dev
Go version : go1.27.4
Platform   : linux/amd64
```

Example JSON output (`dbops version --json`):

```json
{
  "version": "0.1.0-dev",
  "go_version": "go1.27.4",
  "os": "linux",
  "arch": "amd64"
}
```

### Planned (Future Milestones — Not Yet Implemented)

Invoking `inspect` or `validate` currently exits with code `2` (`ExitUsageError`) until their milestones are implemented:

```bash
dbops inspect --json backup.sql
dbops validate --company TENANT001 backup.sql
dbops validate --company TENANT001 --rules rules.json --json backup.sql
```

## Testing

```bash
GOTOOLCHAIN=local go vet ./...
GOTOOLCHAIN=local go test ./...
GOTOOLCHAIN=local go test -race ./...
GOTOOLCHAIN=local go test -cover ./...
```

### Exit Codes

| Exit Code | Meaning |
| :--- | :--- |
| `0` | Validation or inspection completed successfully (`PASS`) |
| `1` | Runtime or I/O error (including unreadable files or context cancellation) |
| `2` | Invalid CLI arguments, flags, or rule configuration |
| `3` | Confirmed tenant isolation violation |
| `4` | Incomplete or unsupported validation coverage (fail-closed) |

## Planned Security & Operational Design Guarantees (Post-Milestone 1)

Once the SQL inspection and tenant validation milestones are implemented, DBOps is designed to enforce:
- **Strictly Read-Only & Offline**: Never execute SQL statements, modify input files, open network connections, collect telemetry, or read database credentials.
- **Fail-Closed Validation**: Never return `0` (`PASS`) on empty files, comment-only files, all-exempt dumps, missing schemas, or unsupported SQL constructs.
- **Redacted & Sanitized Output**: Redact actual tenant identifiers by default in logs and reports, never expose raw SQL payloads in errors, and sanitize untrusted identifiers and filenames against terminal control characters.
- **Explicit Scope Boundaries**: Passing tenant validation will confirm tenant isolation across covered statements—it will **not** prove source export completeness or actual MySQL database recoverability.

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
