package discover

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func touch(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFindRootWalksUp(t *testing.T) {
	repo := t.TempDir()
	touch(t, filepath.Join(repo, ".harness", "impl", ".1.impl"))
	deep := filepath.Join(repo, "a", "b")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	root, err := FindRoot(deep)
	if err != nil {
		t.Fatal(err)
	}
	if root.Harness != filepath.Join(repo, ".harness") {
		t.Fatalf("harness = %s", root.Harness)
	}
	if root.Impl != filepath.Join(repo, ".harness", "impl") {
		t.Fatalf("impl = %s", root.Impl)
	}
}

func TestFindRootMissing(t *testing.T) {
	if _, err := FindRoot(t.TempDir()); !errors.Is(err, ErrNoHarness) {
		t.Fatalf("err = %v", err)
	}
}

func TestImplRootFromSettings(t *testing.T) {
	repo := t.TempDir()
	touch(t, filepath.Join(repo, ".harness", "meta7.yaml"))
	if err := os.WriteFile(filepath.Join(repo, ".harness", "meta7.yaml"), []byte("version: 1\nimpl: plans/run # c\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	root, err := FindRoot(repo)
	if err != nil {
		t.Fatal(err)
	}
	if root.Impl != filepath.Join(repo, "plans", "run") {
		t.Fatalf("impl = %s", root.Impl)
	}
}

func TestEntriesPairAndOrphans(t *testing.T) {
	repo := t.TempDir()
	impl := filepath.Join(repo, ".harness", "impl")
	touch(t, filepath.Join(impl, ".83-fmt.impl"))
	touch(t, filepath.Join(impl, ".83-fmt.state.graph"))
	touch(t, filepath.Join(impl, ".9-only.impl"))
	touch(t, filepath.Join(impl, ".10-state-only.state.graph"))
	touch(t, filepath.Join(impl, ".refactor-plan.state.graph"))
	touch(t, filepath.Join(repo, ".harness", "done", ".01.impl"))
	touch(t, filepath.Join(impl, "notes.md"))
	root, err := FindRoot(repo)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := Entries(root)
	if err != nil {
		t.Fatal(err)
	}
	var stems []string
	for _, e := range entries {
		stems = append(stems, string(e.Bucket)+":"+e.Stem)
	}
	want := []string{"impl:9-only", "impl:10-state-only", "impl:83-fmt", "impl:refactor-plan", "done:01"}
	if len(stems) != len(want) {
		t.Fatalf("stems = %v", stems)
	}
	for i := range want {
		if stems[i] != want[i] {
			t.Fatalf("stems = %v, want %v", stems, want)
		}
	}
	if !entries[2].Paired() || entries[0].Paired() || entries[1].Paired() {
		t.Fatalf("pairing wrong: %+v", entries)
	}
}
