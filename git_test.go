package main

import (
	"os"
	"os/exec"
	"testing"
)

func TestCommitChangesFromSubdirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	runGit := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("git", args...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return string(out)
	}
	runGit("init", "-q")
	if err := os.Mkdir("nested", 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("file.txt", []byte("staged"), 0644); err != nil {
		t.Fatal(err)
	}
	runGit("add", "file.txt")
	if err := os.WriteFile("file.txt", []byte("unstaged"), 0644); err != nil {
		t.Fatal(err)
	}
	t.Chdir("nested")
	opts := commitOptions{AuthorName: "Test", AuthorEmail: "test@example.com"}
	if err := commitChanges("commit from nested directory", opts); err != nil {
		t.Fatal(err)
	}
	if got := runGit("show", "HEAD:file.txt"); got != "staged" {
		t.Fatalf("committed content = %q, want staged version", got)
	}
}
