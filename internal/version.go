package internal

import (
	"fmt"
	"runtime/debug"
	"strconv"
	"time"
)

// Version returns the application version
// Based on Caddy versioning (https://github.com/caddyserver/caddy/pull/4931)
func Version() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}

	var vcsRevision string
	var vcsTime time.Time
	var vcsModified bool
	for _, setting := range bi.Settings {
		switch setting.Key {
		case "vcs.revision":
			vcsRevision = setting.Value
		case "vcs.time":
			vcsTime, _ = time.Parse(time.RFC3339, setting.Value)
		case "vcs.modified":
			vcsModified, _ = strconv.ParseBool(setting.Value)
		}
	}
	var modified string
	if vcsModified {
		modified = "+modified"
	}

	return fmt.Sprintf("%s%s (%s)", vcsRevision, modified, vcsTime.Format(time.RFC3339))
}
