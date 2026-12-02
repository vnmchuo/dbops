package cli

// Centralized process exit codes for DBOps.
// Future validation precedence is:
// ExitUsageError (2) > ExitRuntimeError (1) > ExitValidationFailed (3) > ExitIncomplete (4) > ExitOK (0).
const (
	ExitOK               = 0
	ExitRuntimeError     = 1
	ExitUsageError       = 2
	ExitValidationFailed = 3
	ExitIncomplete       = 4
)
