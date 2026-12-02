package report

import (
	"encoding/json"
	"fmt"
	"io"
	"runtime"
	"strings"
)

// DefaultVersion is the fallback development version used when no build-time
// version override is supplied.
const DefaultVersion = "0.1.0-dev"

// Version holds the application version and may be overridden at build time via:
// -ldflags "-X dbops/internal/report.Version=<version>"
var Version = DefaultVersion

// VersionInfo describes the deterministic version and runtime payload emitted
// by the version command.
type VersionInfo struct {
	Version   string `json:"version"`
	GoVersion string `json:"go_version"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
}

// CurrentVersionInfo returns the resolved application version along with
// dynamic Go runtime platform details.
func CurrentVersionInfo() VersionInfo {
	v := strings.TrimSpace(Version)
	if v == "" {
		v = DefaultVersion
	}

	return VersionInfo{
		Version:   v,
		GoVersion: runtime.Version(),
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
	}
}

// WriteVersionText writes VersionInfo in human-readable format.
func WriteVersionText(w io.Writer, info VersionInfo) error {
	_, err := fmt.Fprintf(
		w,
		"DBOps %s\nGo version : %s\nPlatform   : %s/%s\n",
		info.Version,
		info.GoVersion,
		info.OS,
		info.Arch,
	)
	return err
}

// WriteVersionJSON writes VersionInfo as deterministic indented JSON.
func WriteVersionJSON(w io.Writer, info VersionInfo) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(info)
}
