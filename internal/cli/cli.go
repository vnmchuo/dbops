package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
)

const globalUsage = `DBOps — Database Operations and Safety Toolkit

Usage:
  dbops <command> [flags] [arguments]

Available Commands:
  version     Print DBOps version and Go runtime information
  help        Show help information

Planned Commands (not yet implemented):
  inspect     Inspect MySQL dump structure and metadata
  validate    Validate tenant isolation (CompanyID) in a MySQL dump

Global Flags:
  -h, --help  Show help information

Run "dbops <command> --help" for command-specific flags and usage.
`

// Run executes the CLI command router without calling os.Exit, returning the
// exit code defined in exitcode.go.
//
// Callers must supply a non-nil context and non-nil stdout and stderr writers.
func Run(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	if err := ctx.Err(); err != nil {
		_, _ = fmt.Fprintf(stderr, "error: operation cancelled: %v\n", err)
		return ExitRuntimeError
	}

	fs := flag.NewFlagSet("dbops", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return writeUsage(stdout, stderr, globalUsage)
		}
		return failUsage(stderr, err.Error(), globalUsage)
	}

	if fs.NArg() == 0 {
		return failUsage(stderr, "missing command", globalUsage)
	}

	cmd := fs.Arg(0)
	rest := fs.Args()[1:]

	switch cmd {
	case "help":
		if len(rest) > 0 {
			return failUsage(stderr, fmt.Sprintf("unexpected argument %q for help", rest[0]), globalUsage)
		}
		return writeUsage(stdout, stderr, globalUsage)
	case "version":
		return runVersion(ctx, rest, stdout, stderr)
	case "inspect", "validate":
		return failUsage(stderr, fmt.Sprintf("command %q is planned for a future milestone and is not implemented yet", cmd), globalUsage)
	default:
		return failUsage(stderr, fmt.Sprintf("unknown command %q", cmd), globalUsage)
	}
}

func writeUsage(stdout io.Writer, stderr io.Writer, usage string) int {
	if _, err := io.WriteString(stdout, usage); err != nil {
		_, _ = fmt.Fprintf(stderr, "error: failed to write output: %v\n", err)
		return ExitRuntimeError
	}
	return ExitOK
}

func failUsage(stderr io.Writer, msg string, usage string) int {
	_, _ = fmt.Fprintf(stderr, "error: %s\n\n%s", msg, usage)
	return ExitUsageError
}
