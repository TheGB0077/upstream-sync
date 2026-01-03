package diff

import (
	"strings"
	"up-sync/internal/config"

	"github.com/sourcegraph/go-diff/diff"
)

func RewriteDiff(src string, cfg *config.Config) (string, bool, error) {
	if strings.TrimSpace(src) == "" {
		return src, false, nil
	}

	files, err := diff.ParseMultiFileDiff([]byte(src))
	if err != nil {
		return "", false, err
	}

	var kept []*diff.FileDiff
	for _, f := range files {
		path := filePathFromHeader(f)
		if isIgnored(path, cfg.Ignore) {
			continue
		}

		if hasIgnoredExt(path, cfg.IgnoreExt) {
			continue
		}

		newPath, mapped := mapPath(path, cfg)
		if mapped && newPath != path {
			applyRename(f, path, newPath)
		}

		kept = append(kept, f)
	}

	if len(kept) == 0 {
		if cfg.Behavior.DropEmptyPatches {
			return "", true, nil
		}
		return src, false, nil
	}

	out, err := diff.PrintMultiFileDiff(kept)
	if err != nil {
		return "", false, err
	}

	return string(out), false, nil
}

func applyRename(f *diff.FileDiff, oldPath, newPath string) {
	oldA := "a/" + oldPath
	oldB := "b/" + oldPath
	newA := "a/" + newPath
	newB := "b/" + newPath

	origIsDevNull := strings.TrimSpace(f.OrigName) == "/dev/null"
	newIsDevNull := strings.TrimSpace(f.NewName) == "/dev/null"

	// Update OrigName/NewName, preserving /dev/null semantics for create/delete.
	switch {
	case origIsDevNull:
		// New file: keep orig as /dev/null, only rewrite new name.
		f.OrigName = "/dev/null"
		f.NewName = newB
	case newIsDevNull:
		// Deleted file: keep new as /dev/null, only rewrite orig name.
		f.OrigName = newA
		f.NewName = "/dev/null"
	default:
		// Normal modify/rename: rewrite both sides to mapped path.
		f.OrigName = newA
		f.NewName = newB
	}

	//Rewrite git header lines stored in Extended (diff --git, etc).
	for i, line := range f.Extended {
		// Fix the common case: diff --git a/<old> b/<old>
		if strings.HasPrefix(line, "diff --git ") {
			line = strings.ReplaceAll(line, oldA, newA)
			line = strings.ReplaceAll(line, oldB, newB)

			// Also handle diffs where 'diff --git' might mention the path without a/b prefix
			// (less common, but harmless):
			line = strings.ReplaceAll(line, " "+oldPath+" ", " "+newPath+" ")
			f.Extended[i] = line
			continue
		}

		// Some diffs may carry ---/+++ lines in Extended; make them consistent too.
		if strings.HasPrefix(line, "--- ") {
			// For new files, this must remain /dev/null
			if origIsDevNull {
				f.Extended[i] = "--- /dev/null"
			} else {
				f.Extended[i] = strings.ReplaceAll(line, oldA, newA)
			}
			continue
		}
		if strings.HasPrefix(line, "+++ ") {
			// For deleted files, this must remain /dev/null
			if newIsDevNull {
				f.Extended[i] = "+++ /dev/null"
			} else {
				f.Extended[i] = strings.ReplaceAll(line, oldB, newB)
			}
			continue
		}

		// Keep renamed metadata consistent
		if strings.HasPrefix(line, "rename from ") && strings.TrimPrefix(line, "rename from ") == oldPath {
			f.Extended[i] = "rename from " + newPath
			continue
		}
		if strings.HasPrefix(line, "rename to ") && strings.TrimPrefix(line, "rename to ") == oldPath {
			f.Extended[i] = "rename to " + newPath
			continue
		}
	}
}
