package authz

import (
	"encoding/json"
	"log/slog"
	"os"
)

// GroupPermissions holds mapping of Entra group GUID -> allowed permissions.
// WARNING: do NOT hardcode live tenant GUIDs in source. Load from configuration
// (environment or a file excluded from VCS) so secrets/identifiers do not leak
// into repository history.
var GroupPermissions = map[string][]string{}

// LoadFromEnv loads GROUP_PERMISSIONS_JSON from environment. Call this after
// environment variables (.env) have been loaded by the application startup.
// If REQUIRE_GROUP_PERMISSIONS=1, this function will exit the process on
// missing/invalid permissions configuration.
func LoadFromEnv() {
	raw := os.Getenv("GROUP_PERMISSIONS_JSON")
	require := os.Getenv("REQUIRE_GROUP_PERMISSIONS") == "1"

	if raw == "" {
		if require {
			slog.Error("GROUP_PERMISSIONS_JSON not set and REQUIRE_GROUP_PERMISSIONS=1; failing startup")
			os.Exit(1)
		}
		slog.Warn("GROUP_PERMISSIONS_JSON not set; continuing without group permissions")
		return
	}

	var parsed map[string][]string
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		slog.Error("failed to parse GROUP_PERMISSIONS_JSON", "err", err)
		if require {
			os.Exit(1)
		}
		return
	}

	if len(parsed) == 0 {
		if require {
			slog.Error("GROUP_PERMISSIONS_JSON is empty and REQUIRE_GROUP_PERMISSIONS=1; failing startup")
			os.Exit(1)
		}
		slog.Warn("GROUP_PERMISSIONS_JSON parsed empty; continuing without group permissions")
		return
	}

	GroupPermissions = parsed
	slog.Info("group permissions loaded", "groups", len(parsed))
}
