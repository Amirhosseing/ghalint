package policy

import "testing"

func TestMatchActionName(t *testing.T) {
	t.Parallel()
	data := []struct {
		pattern string
		name    string
		want    bool
	}{
		// path.Match semantics without "**".
		{"slsa-framework/slsa-github-generator", "slsa-framework/slsa-github-generator", true},
		{"suzuki-shunsuke/tfaction/*", "suzuki-shunsuke/tfaction/foo", true},
		{"suzuki-shunsuke/tfaction/*", "suzuki-shunsuke/tfaction/foo/bar", false},
		{"suzuki-shunsuke/tfaction/*", "suzuki-shunsuke/other/foo", false},

		// "**" spans zero, one and many segments (#1354).
		{"my-private-org/actions/**", "my-private-org/actions", true},
		{"my-private-org/actions/**", "my-private-org/actions/push", true},
		{"my-private-org/actions/**", "my-private-org/actions/push/v2", true},
		{"my-private-org/actions/**", "my-private-org/workflows/push", false},
		{"**/actions/*", "org/actions/push", true},
		{"**/actions/*", "deep/org/actions/push", true},
		{"**/actions/*", "org/actions/push/sub", false},
		{"**", "anything/at/all", true},
		{"org/**/push", "org/push", true},
		{"org/**/push", "org/a/b/push", true},
		{"org/**/push", "org/a/b/pull", false},
		{"org/*/push", "org/a/b/push", false},
	}
	for _, d := range data {
		if got := matchActionName(d.pattern, d.name); got != d.want {
			t.Errorf("matchActionName(%q, %q) = %v, want %v", d.pattern, d.name, got, d.want)
		}
	}
}
