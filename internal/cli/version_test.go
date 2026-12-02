package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"runtime"
	"strings"
	"testing"

	"dbops/internal/report"
)

func TestVersionCommand(t *testing.T) {
	t.Run("human-readable output", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		got := Run(context.Background(), []string{"version"}, &stdout, &stderr)

		if got != ExitOK {
			t.Fatalf("Run(version) = %d, want %d (stderr: %s)", got, ExitOK, stderr.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("expected empty stderr, got: %s", stderr.String())
		}
		out := stdout.String()
		if !strings.Contains(out, "DBOps "+report.CurrentVersionInfo().Version) {
			t.Fatalf("stdout missing version header: %q", out)
		}
		if !strings.Contains(out, "Go version : "+runtime.Version()) {
			t.Fatalf("stdout missing Go version: %q", out)
		}
		if !strings.Contains(out, "Platform   : "+runtime.GOOS+"/"+runtime.GOARCH) {
			t.Fatalf("stdout missing platform: %q", out)
		}
	})

	t.Run("json output", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		got := Run(context.Background(), []string{"version", "--json"}, &stdout, &stderr)

		if got != ExitOK {
			t.Fatalf("Run(version --json) = %d, want %d (stderr: %s)", got, ExitOK, stderr.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("expected empty stderr, got: %s", stderr.String())
		}

		var info report.VersionInfo
		if err := json.Unmarshal(stdout.Bytes(), &info); err != nil {
			t.Fatalf("invalid JSON output: %v\noutput:\n%s", err, stdout.String())
		}
		if info.Version != report.CurrentVersionInfo().Version {
			t.Fatalf("Version = %q, want %q", info.Version, report.CurrentVersionInfo().Version)
		}
		if info.GoVersion != runtime.Version() {
			t.Fatalf("GoVersion = %q, want %q", info.GoVersion, runtime.Version())
		}
		if info.OS != runtime.GOOS {
			t.Fatalf("OS = %q, want %q", info.OS, runtime.GOOS)
		}
		if info.Arch != runtime.GOARCH {
			t.Fatalf("Arch = %q, want %q", info.Arch, runtime.GOARCH)
		}
	})

	t.Run("help flags", func(t *testing.T) {
		for _, flagArg := range []string{"--help", "-h"} {
			var stdout, stderr bytes.Buffer
			got := Run(context.Background(), []string{"version", flagArg}, &stdout, &stderr)

			if got != ExitOK {
				t.Fatalf("Run(version %s) = %d, want %d", flagArg, got, ExitOK)
			}
			if stderr.Len() != 0 {
				t.Fatalf("expected empty stderr for %s, got: %s", flagArg, stderr.String())
			}
			if !strings.Contains(stdout.String(), "dbops version [flags]") {
				t.Fatalf("stdout missing version usage: %q", stdout.String())
			}
		}
	})

	t.Run("invalid flags and positional arguments", func(t *testing.T) {
		tests := []struct {
			name          string
			args          []string
			wantStderrSub string
		}{
			{
				name:          "unknown version flag",
				args:          []string{"version", "--unknown"},
				wantStderrSub: "flag provided but not defined",
			},
			{
				name:          "unexpected positional argument",
				args:          []string{"version", "extra"},
				wantStderrSub: `unexpected argument "extra" for version`,
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				var stdout, stderr bytes.Buffer
				got := Run(context.Background(), tc.args, &stdout, &stderr)

				if got != ExitUsageError {
					t.Fatalf("Run(%v) = %d, want %d", tc.args, got, ExitUsageError)
				}
				if stdout.Len() != 0 {
					t.Fatalf("expected empty stdout, got: %s", stdout.String())
				}
				if !strings.Contains(stderr.String(), tc.wantStderrSub) {
					t.Fatalf("stderr %q missing %q", stderr.String(), tc.wantStderrSub)
				}
			})
		}
	})

	t.Run("writer failure returns runtime error", func(t *testing.T) {
		for _, args := range [][]string{{"version"}, {"version", "--json"}} {
			var stderr bytes.Buffer
			got := Run(context.Background(), args, errWriter{err: errors.New("disk full")}, &stderr)

			if got != ExitRuntimeError {
				t.Fatalf("Run(%v) with failing stdout = %d, want %d", args, got, ExitRuntimeError)
			}
			if !strings.Contains(stderr.String(), "failed to write version output") {
				t.Fatalf("stderr = %q, expected write failure message", stderr.String())
			}
		}
	})

	t.Run("cancelled context inside runVersion", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		var stdout, stderr bytes.Buffer
		got := runVersion(ctx, nil, &stdout, &stderr)
		if got != ExitRuntimeError {
			t.Fatalf("runVersion with cancelled context = %d, want %d", got, ExitRuntimeError)
		}
		if !strings.Contains(stderr.String(), "operation cancelled") {
			t.Fatalf("stderr = %q, expected cancellation message", stderr.String())
		}
	})
}
