package state

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStateLoadSave(t *testing.T) {
	tmpDir := t.TempDir()

	// Test LoadState with no state file
	state, err := LoadState(tmpDir)
	if err != nil {
		t.Fatalf("LoadState failed: %v", err)
	}
	if state.LastCommitHash != "" {
		t.Errorf("Expected empty LastCommitHash, got %s", state.LastCommitHash)
	}

	// Test SaveState
	newState := &State{
		LastCommitHash: "abc1234",
	}
	if err := SaveState(tmpDir, newState); err != nil {
		t.Fatalf("SaveState failed: %v", err)
	}

	// Verify file exists
	statePath := filepath.Join(tmpDir, StateFileName)
	if _, err := os.Stat(statePath); os.IsNotExist(err) {
		t.Errorf("State file not created at %s", statePath)
	}

	// Test LoadState with existing state file
	loadedState, err := LoadState(tmpDir)
	if err != nil {
		t.Fatalf("LoadState failed: %v", err)
	}
	if loadedState.LastCommitHash != "abc1234" {
		t.Errorf("Expected LastCommitHash abc1234, got %s", loadedState.LastCommitHash)
	}
}
