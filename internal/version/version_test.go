package version

import "testing"

func TestString(t *testing.T) {
	Version, Commit, Date = "1.2.3", "abc1234", "2026-11-30T00:00:00Z"
	t.Cleanup(func() { Version, Commit, Date = "", "", "" })
	if got, want := String(), "1.2.3 (abc1234, 2026-11-30T00:00:00Z)"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	Commit, Date = "", ""
	if got := String(); got != "1.2.3" {
		t.Errorf("String() = %q, want 1.2.3", got)
	}
}
