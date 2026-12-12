package repository

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Use the system upload-pack behind a test-only SSH transport. No remote
// service, credentials or local-path support in the application are needed.
func TestRemoteLifecycle(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()
	remote := filepath.Join(root, "origin")
	if err := os.Mkdir(remote, 0700); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Dir = remote
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%q: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-b", "primary")
	git("config", "user.name", "Fixture")
	git("config", "user.email", "dev@example.org")
	commit := func(s string) string {
		if err := os.WriteFile(filepath.Join(remote, "file"), []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
		git("add", "file")
		git("commit", "-m", s)
		return git("rev-parse", "HEAD")
	}
	first := commit("one")
	second := commit("two")
	git("branch", "obsolete")
	wrapper := filepath.Join(root, "ssh")
	if err := os.WriteFile(wrapper, []byte("#!/bin/sh\nexec git-upload-pack \"$READER_FIXTURE\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", root+":"+os.Getenv("PATH"))
	t.Setenv("READER_FIXTURE", remote)
	t.Setenv("HOME", root)
	r, err := Clone(ctx, root, "ssh://git@fixture.test/project.git")
	if err != nil {
		t.Fatal(err)
	}
	read := func(want string, args ...string) {
		t.Helper()
		v, e := r.Run(ctx, args...)
		if e != nil || strings.TrimSpace(v) != want {
			t.Fatalf("%v: %q want %q (%v)", args, v, want, e)
		}
	}
	read("true", "rev-parse", "--is-bare-repository")
	read("false", "rev-parse", "--is-shallow-repository")
	read(second, "rev-parse", "obsolete")
	git("checkout", "-b", "new")
	third := commit("three")
	git("branch", "-f", "primary", first)
	git("branch", "-D", "obsolete")
	if err = r.Fetch(ctx); err != nil {
		t.Fatal(err)
	}
	read("new", "symbolic-ref", "--short", "HEAD")
	read("new\nprimary", "for-each-ref", "--format=%(refname:short)", "refs/heads")
	read(first, "rev-parse", "primary")
	read(third, "rev-parse", "new")
	read("two", "show", second+":file")
	t.Setenv("READER_FIXTURE", filepath.Join(root, "missing"))
	if r.Fetch(ctx) == nil {
		t.Fatal("expected a failed fetch")
	}
	read(third, "rev-parse", "new")
	read(first, "rev-parse", "primary")
}
