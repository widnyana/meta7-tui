package main

import "testing"

func TestVersionLineDefaultsToDev(t *testing.T) {
	if got := versionLine(); got != "meta7-tui dev" {
		t.Fatalf("versionLine = %q", got)
	}
	old := version
	t.Cleanup(func() { version = old })
	version = "v1.2.3-4-gabc1234"
	if got := versionLine(); got != "meta7-tui v1.2.3-4-gabc1234" {
		t.Fatalf("versionLine = %q", got)
	}
}
