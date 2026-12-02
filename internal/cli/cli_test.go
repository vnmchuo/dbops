package cli

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

type errWriter struct {
	err error
}

func (e errWriter) Write(_ []byte) (int, error) {
	return 0, e.err
}

func TestRunRouting(t *testing.T) {
	tests := []struct {
		name          string
		args          []string
		wantCode      int
		wantStdoutSub string
		wantStderrSub string
		wantEmptyOut  bool
		wantEmptyErr  bool
	}{
		{
			name:          "no arguments",
			args:          nil,
			wantCode:      ExitUsageError,
			wantStderrSub: "missing command",
			wantEmptyOut:  true,
		},
		{
			name:          "unknown command",
			args:          []string{"unknown"},
			wantCode:      ExitUsageError,
			wantStderrSub: `unknown command "unknown"`,
			wantEmptyOut:  true,
		},
		{
			name:          "global --help",
			args:          []string{"--help"},
			wantCode:      ExitOK,
			wantStdoutSub: "Available Commands:",
			wantEmptyErr:  true,
		},
		{
			name:          "global -h",
			args:          []string{"-h"},
			wantCode:      ExitOK,
			wantStdoutSub: "Usage:",
			wantEmptyErr:  true,
		},
		{
			name:          "help command",
			args:          []string{"help"},
			wantCode:      ExitOK,
			wantStdoutSub: "Planned Commands (not yet implemented):",
			wantEmptyErr:  true,
		},
		{
			name:          "help with unexpected argument",
			args:          []string{"help", "extra"},
			wantCode:      ExitUsageError,
			wantStderrSub: `unexpected argument "extra" for help`,
			wantEmptyOut:  true,
		},
		{
			name:          "unknown global flag",
			args:          []string{"--does-not-exist"},
			wantCode:      ExitUsageError,
			wantStderrSub: "flag provided but not defined",
			wantEmptyOut:  true,
		},
		{
			name:          "planned inspect command",
			args:          []string{"inspect", "backup.sql"},
			wantCode:      ExitUsageError,
			wantStderrSub: `command "inspect" is planned for a future milestone`,
			wantEmptyOut:  true,
		},
		{
			name:          "planned validate command",
			args:          []string{"validate", "--company", "TENANT001", "backup.sql"},
			wantCode:      ExitUsageError,
			wantStderrSub: `command "validate" is planned for a future milestone`,
			wantEmptyOut:  true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			got := Run(context.Background(), tc.args, &stdout, &stderr)

			if got != tc.wantCode {
				t.Fatalf("Run(%v) = %d, want %d\nstdout: %s\nstderr: %s", tc.args, got, tc.wantCode, stdout.String(), stderr.String())
			}
			if tc.wantEmptyOut && stdout.Len() != 0 {
				t.Fatalf("expected empty stdout, got: %s", stdout.String())
			}
			if tc.wantEmptyErr && stderr.Len() != 0 {
				t.Fatalf("expected empty stderr, got: %s", stderr.String())
			}
			if tc.wantStdoutSub != "" && !strings.Contains(stdout.String(), tc.wantStdoutSub) {
				t.Fatalf("stdout %q does not contain %q", stdout.String(), tc.wantStdoutSub)
			}
			if tc.wantStderrSub != "" && !strings.Contains(stderr.String(), tc.wantStderrSub) {
				t.Fatalf("stderr %q does not contain %q", stderr.String(), tc.wantStderrSub)
			}
		})
	}
}

func TestRunCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var stdout, stderr bytes.Buffer
	got := Run(ctx, []string{"version"}, &stdout, &stderr)

	if got != ExitRuntimeError {
		t.Fatalf("Run with cancelled context = %d, want %d", got, ExitRuntimeError)
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout on cancellation, got: %s", stdout.String())
	}
	if !strings.Contains(stderr.String(), "operation cancelled") {
		t.Fatalf("stderr = %q, expected cancellation message", stderr.String())
	}
}

func TestRunHelpWriteFailure(t *testing.T) {
	var stderr bytes.Buffer
	got := Run(context.Background(), []string{"help"}, errWriter{err: errors.New("broken pipe")}, &stderr)

	if got != ExitRuntimeError {
		t.Fatalf("Run with failing stdout = %d, want %d", got, ExitRuntimeError)
	}
	if !strings.Contains(stderr.String(), "failed to write output") {
		t.Fatalf("stderr = %q, expected write failure message", stderr.String())
	}
}

func TestRunNoDuplicateFlagError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	got := Run(context.Background(), []string{"--invalid-flag"}, &stdout, &stderr)

	if got != ExitUsageError {
		t.Fatalf("got exit %d, want %d", got, ExitUsageError)
	}
	count := strings.Count(stderr.String(), "flag provided but not defined")
	if count != 1 {
		t.Fatalf("expected flag error once, got %d occurrences in:\n%s", count, stderr.String())
	}
}
