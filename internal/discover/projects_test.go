package discover

import "testing"

func TestFilterProjectsSupportsSubsequenceMatch(t *testing.T) {
	input := []Project{
		{Name: "pilot-repo", Path: "/tmp/pilot-repo"},
		{Name: "alpha", Path: "/tmp/alpha"},
	}
	got := FilterProjects(input, "plr")
	if len(got) != 1 || got[0].Name != "pilot-repo" {
		t.Fatalf("expected subsequence query to match project name, got %+v", got)
	}
}
