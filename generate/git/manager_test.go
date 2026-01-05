package git

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
)

func TestGitOperations(t *testing.T) {
	tmpDir := t.TempDir()

	// Init Repo
	r, err := git.PlainInit(tmpDir, false)
	if err != nil {
		t.Fatalf("PlainInit failed: %v", err)
	}
	w, err := r.Worktree()
	if err != nil {
		t.Fatalf("Worktree failed: %v", err)
	}

	// Commit 1: Add file1
	file1Path := filepath.Join(tmpDir, "file1.txt")
	if err := os.WriteFile(file1Path, []byte("content1"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Add("file1.txt"); err != nil {
		t.Fatal(err)
	}
	commit1, err := w.Commit("commit 1", &git.CommitOptions{
		Author: &object.Signature{
			Name:  "Test",
			Email: "test@example.com",
			When:  time.Now(),
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Test GetHeadCommitHash
	headHash, err := GetHeadCommitHash(tmpDir)
	if err != nil {
		t.Fatalf("GetHeadCommitHash failed: %v", err)
	}
	if headHash != commit1.String() {
		t.Errorf("Expected HEAD %s, got %s", commit1.String(), headHash)
	}

	// Commit 2: Modify file1, Add file2
	if err := os.WriteFile(file1Path, []byte("content1 modified"), 0644); err != nil {
		t.Fatal(err)
	}
	file2Path := filepath.Join(tmpDir, "file2.txt")
	if err := os.WriteFile(file2Path, []byte("content2"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Add("file1.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Add("file2.txt"); err != nil {
		t.Fatal(err)
	}
	commit2, err := w.Commit("commit 2", &git.CommitOptions{
		Author: &object.Signature{
			Name:  "Test",
			Email: "test@example.com",
			When:  time.Now(),
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Test GetChangedFiles
	changedFiles, err := GetChangedFiles(tmpDir, commit1.String(), commit2.String())
	if err != nil {
		t.Fatalf("GetChangedFiles failed: %v", err)
	}

	// Expect file1.txt and file2.txt
	expected := map[string]bool{
		"file1.txt": true,
		"file2.txt": true,
	}
	if len(changedFiles) != 2 {
		t.Errorf("Expected 2 changed files, got %d: %v", len(changedFiles), changedFiles)
	}
	for _, f := range changedFiles {
		if !expected[f] {
			t.Errorf("Unexpected changed file: %s", f)
		}
	}
}
