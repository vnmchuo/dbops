# Security Model & Threat Considerations — DBOps MVP

## 1. Security Posture

DBOps MVP is a **strictly read-only, offline static inspection CLI**.

### Mandatory Guarantees
1. **No SQL Execution**: Never executes, evaluates, or forwards SQL to any database engine.
2. **Read-Only Regular File Access**: Opens input dumps read-only (`os.Open`) and verifies via `f.Stat()` on the opened file descriptor (avoiding path TOCTOU races) that the target is a regular file. Never modifies input files.
3. **Offline & Zero Telemetry**: Opens zero database or network connections and performs zero telemetry or outbound requests.
4. **No Credentials**: Never reads `.env`, `.my.cnf`, secrets, or corporate credentials.
5. **Sensitive Data Minimization**:
   - Actual tenant identifiers are **redacted by default** in logs and reports.
   - Raw SQL row payloads are never exposed in error messages or findings.
   - Untrusted filenames, SQL identifiers, and dump fragments are sanitized/escaped against terminal control characters (e.g., ANSI escape sequences, CR/BS injection) before rendering.

## 2. Threat Model (Untrusted Input Handling)

All filenames, identifiers, JSON rules, and SQL dump contents are treated as **untrusted input**:

| Threat | Mitigation |
| :--- | :--- |
| **Memory Exhaustion / OOM** | Bounded read buffer, tuple-at-a-time streaming, explicit limits on token size (`16 MiB`), identifier size (`256 B`), schemas (`64`), tables (`4,096`), columns/table (`512`), parse depth (`32`), retained findings (`100`), and config size (`1 MiB`). |
| **Findings / Log Flooding** | Retained findings capped at `MaxFindings` while maintaining exact counts safely; partial-count flag emitted if parsing stops early. |
| **Bypass via Unsupported SQL or Opaque Modes** | Directive allowlisting; fail closed (`exit 4`) on unknown executable comments, `ANSI_QUOTES`, `NO_BACKSLASH_ESCAPES`, `ON DUPLICATE KEY UPDATE`, `INSERT ... SELECT`, `ALTER TABLE` mutations, and missing schemas. |
| **Vacuous False-Pass** | Empty, comment-only, all-exempt, or zero-validated-row inputs fail closed as `INCOMPLETE` (`exit 4`); no `--strict=false` flag exists. |
| **Cross-Database Schema Confusion** | Schemas are strictly namespaced by `(database, table)` and invalidated on `DROP TABLE IF EXISTS`. |
| **Terminal / Log Injection** | Control characters stripped or escaped when formatting filenames, table names, or diagnostic messages. |
| **Symlink / Special-File Blocking** | `f.Stat()` regular-file check prevents blocking reads on directories, FIFOs, or device nodes. |

## 3. Synthetic Data Policy

- Only synthetic test data may exist in `testdata/`, tests, benchmarks, or documentation.
- Never access, upload, commit, or use real corporate SQL dumps, credentials, customer IDs, or production schemas.
