package report

import (
	"bytes"
	"encoding/json"
	"errors"
	"runtime"
	"strings"
	"testing"
)

type failingWriter struct {
	err error
}

func (f failingWriter) Write(_ []byte) (int, error) {
	return 0, f.err
}

func TestCurrentVersionInfo(t *testing.T) {
	orig := Version
	t.Cleanup(func() { Version = orig })

	tests := []struct {
		name        string
		version     string
		wantVersion string
	}{
		{
			name:        "default version",
			version:     DefaultVersion,
			wantVersion: DefaultVersion,
		},
		{
			name:        "empty falls back to default",
			version:     "",
			wantVersion: DefaultVersion,
		},
		{
			name:        "whitespace falls back to default",
			version:     "   \t\n ",
			wantVersion: DefaultVersion,
		},
		{
			name:        "custom build version",
			version:     "1.2.3",
			wantVersion: "1.2.3",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			Version = tc.version
			got := CurrentVersionInfo()

			if got.Version != tc.wantVersion {
				t.Fatalf("Version = %q, want %q", got.Version, tc.wantVersion)
			}
			if got.GoVersion != runtime.Version() {
				t.Fatalf("GoVersion = %q, want %q", got.GoVersion, runtime.Version())
			}
			if got.OS != runtime.GOOS {
				t.Fatalf("OS = %q, want %q", got.OS, runtime.GOOS)
			}
			if got.Arch != runtime.GOARCH {
				t.Fatalf("Arch = %q, want %q", got.Arch, runtime.GOARCH)
			}
		})
	}
}

func TestWriteVersionText(t *testing.T) {
	info := VersionInfo{
		Version:   "0.1.0-dev",
		GoVersion: "go1.27.4",
		OS:        "linux",
		Arch:      "amd64",
	}

	var buf bytes.Buffer
	if err := WriteVersionText(&buf, info); err != nil {
		t.Fatalf("WriteVersionText returned unexpected error: %v", err)
	}

	want := "DBOps 0.1.0-dev\nGo version : go1.27.4\nPlatform   : linux/amd64\n"
	if buf.String() != want {
		t.Fatalf("WriteVersionText output =\n%q\nwant:\n%q", buf.String(), want)
	}
}

func TestWriteVersionJSON(t *testing.T) {
	info := VersionInfo{
		Version:   "0.1.0-dev",
		GoVersion: "go1.27.4",
		OS:        "linux",
		Arch:      "amd64",
	}

	var buf bytes.Buffer
	if err := WriteVersionJSON(&buf, info); err != nil {
		t.Fatalf("WriteVersionJSON returned unexpected error: %v", err)
	}

	var raw map[string]any
	if err := json.Unmarshal(buf.Bytes(), &raw); err != nil {
		t.Fatalf("output is not valid JSON: %v\noutput: %s", err, buf.String())
	}

	if len(raw) != 4 {
		t.Fatalf("expected exactly 4 JSON fields, got %d: %v", len(raw), raw)
	}

	var decoded VersionInfo
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("failed to decode VersionInfo JSON: %v", err)
	}
	if decoded != info {
		t.Fatalf("decoded VersionInfo = %+v, want %+v", decoded, info)
	}
	if !strings.HasSuffix(buf.String(), "\n") {
		t.Fatalf("expected trailing newline in JSON output")
	}
}

func TestWriteVersionFailures(t *testing.T) {
	info := CurrentVersionInfo()
	boom := errors.New("write failed")

	if err := WriteVersionText(failingWriter{err: boom}, info); !errors.Is(err, boom) {
		t.Fatalf("WriteVersionText error = %v, want %v", err, boom)
	}
	if err := WriteVersionJSON(failingWriter{err: boom}, info); !errors.Is(err, boom) {
		t.Fatalf("WriteVersionJSON error = %v, want %v", err, boom)
	}
}
