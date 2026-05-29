package authz

import (
	"log/slog"
	"sync"
)

var (
	groupPermissions map[string][]string
	mu               sync.RWMutex
)

func SetGroupPermissions(gp map[string][]string) {
	mu.Lock()
	defer mu.Unlock()
	groupPermissions = gp
	slog.Info("RBAC injected", "group_count", len(groupPermissions))
}

func HasPermission(groups []string, permission string) bool {
	mu.RLock()
	defer mu.RUnlock()

	if groupPermissions == nil {
		// safety guard
		return false
	}

	for _, g := range groups {
		perms := groupPermissions[g]

		for _, p := range perms {
			if p == "*" || p == permission {
				return true
			}
		}
	}

	return false
}

func GetPermissions(groups []string) []string {
	mu.RLock()
	defer mu.RUnlock()

	if groupPermissions == nil {
		return []string{}
	}

	permSet := map[string]bool{}
	hasWildcard := false

	for _, g := range groups {
		perms := groupPermissions[g]

		for _, p := range perms {
			if p == "*" {
				hasWildcard = true
				continue
			}
			permSet[p] = true
		}
	}

	if hasWildcard {
		for _, perms := range groupPermissions {
			for _, p := range perms {
				if p == "*" {
					continue
				}
				permSet[p] = true
			}
		}
	}

	var result []string
	for k := range permSet {
		result = append(result, k)
	}

	return result
}
