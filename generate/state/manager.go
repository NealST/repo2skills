package state

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const StateFileName = ".r2s.state"

type State struct {
	LastCommitHash string `json:"last_commit_hash"`
}

// LoadState loads the state from the project root
func LoadState(repoPath string) (*State, error) {
	statePath := filepath.Join(repoPath, StateFileName)
	if _, err := os.Stat(statePath); os.IsNotExist(err) {
		return &State{}, nil
	}

	content, err := os.ReadFile(statePath)
	if err != nil {
		return nil, err
	}

	var state State
	if err := json.Unmarshal(content, &state); err != nil {
		return nil, err
	}

	return &state, nil
}

// SaveState saves the state to the project root
func SaveState(repoPath string, state *State) error {
	statePath := filepath.Join(repoPath, StateFileName)
	content, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(statePath, content, 0644)
}
