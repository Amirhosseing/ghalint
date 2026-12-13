package policy

import (
	"path"
	"strings"
)

// matchActionName reports whether an action name matches an exclusion glob.
//
// It is path.Match extended with the doublestar convention: a segment that is
// exactly "**" matches zero or more segments, so "org/actions/**" covers
// "org/actions/x", "org/actions/x/y" and the directory itself. Everything else,
// including a single "*", keeps path.Match semantics (it does not cross "/").
// The common case without "**" takes path.Match directly.
func matchActionName(pattern, name string) bool {
	if !strings.Contains(pattern, "**") {
		matched, _ := path.Match(pattern, name)
		return matched
	}
	return matchSegments(strings.Split(pattern, "/"), strings.Split(name, "/"))
}

func matchSegments(pattern, name []string) bool {
	for len(pattern) > 0 {
		if pattern[0] == "**" {
			if len(pattern) == 1 {
				return true
			}
			for i := 0; i <= len(name); i++ {
				if matchSegments(pattern[1:], name[i:]) {
					return true
				}
			}
			return false
		}
		if len(name) == 0 {
			return false
		}
		matched, _ := path.Match(pattern[0], name[0])
		if !matched {
			return false
		}
		pattern, name = pattern[1:], name[1:]
	}
	return len(name) == 0
}
