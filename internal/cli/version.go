package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"

	"dbops/internal/report"
)

const versionUsage = `Print DBOps version and Go runtime information.

Usage:
  dbops version [flags]

Flags:
  --json      Output version information as JSON
  -h, --help  Show help for version
`

func runVersion(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	if err := ctx.Err(); err != nil {
		_, _ = fmt.Fprintf(stderr, "error: operation cancelled: %v\n", err)
		return ExitRuntimeError
	}

	fs := flag.NewFlagSet("version", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	jsonOutput := fs.Bool("json", false, "Output version information as JSON")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return writeUsage(stdout, stderr, versionUsage)
		}
		return failUsage(stderr, err.Error(), versionUsage)
	}

	if fs.NArg() > 0 {
		return failUsage(stderr, fmt.Sprintf("unexpected argument %q for version", fs.Arg(0)), versionUsage)
	}

	if err := ctx.Err(); err != nil {
		_, _ = fmt.Fprintf(stderr, "error: operation cancelled: %v\n", err)
		return ExitRuntimeError
	}

	info := report.CurrentVersionInfo()
	var writeErr error
	if *jsonOutput {
		writeErr = report.WriteVersionJSON(stdout, info)
	} else {
		writeErr = report.WriteVersionText(stdout, info)
	}

	if writeErr != nil {
		_, _ = fmt.Fprintf(stderr, "error: failed to write version output: %v\n", writeErr)
		return ExitRuntimeError
	}

	return ExitOK
}
