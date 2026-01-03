package diff

import (
	"path/filepath"
	"slices"
	"strings"
	"up-sync/internal/config"

	"github.com/sourcegraph/go-diff/diff"
)

func filePathFromHeader(f *diff.FileDiff) string {
	// prefer NewName for renames/adds; fall back to OrigName.
	name := f.NewName
	if name == "" || name == "/dev/null" {
		name = f.OrigName
	}
	// Strip leading "a/" or "b/" if present.
	if strings.HasPrefix(name, "a/") || strings.HasPrefix(name, "b/") {
		name = name[2:]
	}
	return name
}

// mapPath supports both exact file renames and directory-prefix renames.
// Example config:
//
//	renames:
//	  "src/old/special.go": "core/special.go"
//	  "src/old/": "core/"
//	  "pkg/legacy/": "modules/"
func mapPath(path string, cfg *config.Config) (string, bool) {
	// Exact file match.
	if newPath, ok := cfg.Renames[path]; ok {
		return newPath, true
	}

	// Directory prefix matches (keys ending with "/").
	var bestFrom, bestTo string
	for from, to := range cfg.Renames {
		if !strings.HasSuffix(from, "/") {
			continue
		}
		if strings.HasPrefix(path, from) {
			// longest prefix wins so nested mappings behave predictably
			if len(from) > len(bestFrom) {
				bestFrom = from
				bestTo = to
			}
		}
	}

	if bestFrom != "" {
		rel := strings.TrimPrefix(path, bestFrom)
		// normalize slashes
		return filepath.ToSlash(bestTo + rel), true
	}

	return path, false
}

func isIgnored(path string, ignores []string) bool {
	for _, pref := range ignores {
		if strings.HasSuffix(pref, "/") {
			if strings.HasPrefix(path, pref) {
				return true
			}
		} else {
			// simple exact match fallback
			if path == pref {
				return true
			}
		}
	}
	return false
}

func hasIgnoredExt(path string, exts []string) bool {
	ext := filepath.Ext(path)
	if ext == "" {
		return false
	}

	if slices.Contains(exts, ext) {
		return true
	}

	return false
}
