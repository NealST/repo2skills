package generate

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/NealST/repo2skills/generate/config"
	"github.com/NealST/repo2skills/generate/model"
	"github.com/NealST/repo2skills/generate/state"

	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
)

func TestIncrementalGeneration(t *testing.T) {
	tmpDir := t.TempDir()

	// 1. Init Git Repo
	r, err := gogit.PlainInit(tmpDir, false)
	if err != nil {
		t.Fatalf("PlainInit failed: %v", err)
	}
	w, err := r.Worktree()
	if err != nil {
		t.Fatalf("Worktree failed: %v", err)
	}

	// 2. Create Project Files
	// package.json
	pkgJson := `{"name": "test-app", "version": "1.0.0"}`
	if err := os.WriteFile(filepath.Join(tmpDir, "package.json"), []byte(pkgJson), 0644); err != nil {
		t.Fatal(err)
	}
	// src/module1/index.ts
	mod1Dir := filepath.Join(tmpDir, "src", "module1")
	if err := os.MkdirAll(mod1Dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mod1Dir, "index.ts"), []byte("console.log('module1');"), 0644); err != nil {
		t.Fatal(err)
	}
	// src/module2/index.ts
	mod2Dir := filepath.Join(tmpDir, "src", "module2")
	if err := os.MkdirAll(mod2Dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mod2Dir, "index.ts"), []byte("console.log('module2');"), 0644); err != nil {
		t.Fatal(err)
	}

	// 3. Commit
	w.Add(".")
	commit1, err := w.Commit("Initial commit", &gogit.CommitOptions{
		Author: &object.Signature{Name: "Test", Email: "test@example.com", When: time.Now()},
	})
	if err != nil {
		t.Fatal(err)
	}

	// 4. Run Generation (Full)
	appConfig := &config.AppConfig{
		LLM: model.LLMConfig{Enabled: false},
	}
	// We need to capture stdout or just check side effects (state file)
	// For this test, we mainly check state file creation and updates.
	// And ideally we would check which modules were processed, but GenerateSourceCodeSkills prints to stdout.
	// We can trust the unit tests for git detection, and here verify state persistence.

	GenerateSourceCodeSkills(tmpDir, appConfig, false)

	// Verify .r2s.state exists and has commit1
	s, err := state.LoadState(tmpDir)
	if err != nil {
		t.Fatalf("LoadState failed: %v", err)
	}
	if s.LastCommitHash != commit1.String() {
		t.Errorf("Expected state hash %s, got %s", commit1.String(), s.LastCommitHash)
	}

	// 5. Modify module1
	if err := os.WriteFile(filepath.Join(mod1Dir, "index.ts"), []byte("console.log('module1 modified');"), 0644); err != nil {
		t.Fatal(err)
	}
	w.Add(".")
	commit2, err := w.Commit("Modify module1", &gogit.CommitOptions{
		Author: &object.Signature{Name: "Test", Email: "test@example.com", When: time.Now()},
	})
	if err != nil {
		t.Fatal(err)
	}

	// 6. Run Generation (Incremental)
	GenerateSourceCodeSkills(tmpDir, appConfig, false)

	// Verify state updated to commit2
	s, err = state.LoadState(tmpDir)
	if err != nil {
		t.Fatalf("LoadState failed: %v", err)
	}
	if s.LastCommitHash != commit2.String() {
		t.Errorf("Expected state hash %s, got %s", commit2.String(), s.LastCommitHash)
	}

	// 7. Run Generation (No changes)
	GenerateSourceCodeSkills(tmpDir, appConfig, false)
	// State should remain same
	s, err = state.LoadState(tmpDir)
	if s.LastCommitHash != commit2.String() {
		t.Errorf("Expected state hash %s, got %s", commit2.String(), s.LastCommitHash)
	}

	// 8. Run Generation (Force)
	GenerateSourceCodeSkills(tmpDir, appConfig, true)
	// State should remain same (updated to HEAD which is still commit2)
	s, err = state.LoadState(tmpDir)
	if s.LastCommitHash != commit2.String() {
		t.Errorf("Expected state hash %s, got %s", commit2.String(), s.LastCommitHash)
	}
}
