package git

import (
	"fmt"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

// GetHeadCommitHash returns the current HEAD commit hash
func GetHeadCommitHash(repoPath string) (string, error) {
	r, err := git.PlainOpen(repoPath)
	if err != nil {
		return "", fmt.Errorf("failed to open repo: %v", err)
	}

	ref, err := r.Head()
	if err != nil {
		return "", fmt.Errorf("failed to get HEAD: %v", err)
	}

	return ref.Hash().String(), nil
}

// GetChangedFiles returns a list of changed files between two commits
func GetChangedFiles(repoPath, fromCommitHash, toCommitHash string) ([]string, error) {
	r, err := git.PlainOpen(repoPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open repo: %v", err)
	}

	fromHash := plumbing.NewHash(fromCommitHash)
	toHash := plumbing.NewHash(toCommitHash)

	fromCommit, err := r.CommitObject(fromHash)
	if err != nil {
		return nil, fmt.Errorf("failed to get commit %s: %v", fromCommitHash, err)
	}

	toCommit, err := r.CommitObject(toHash)
	if err != nil {
		return nil, fmt.Errorf("failed to get commit %s: %v", toCommitHash, err)
	}

	fromTree, err := fromCommit.Tree()
	if err != nil {
		return nil, fmt.Errorf("failed to get tree for commit %s: %v", fromCommitHash, err)
	}

	toTree, err := toCommit.Tree()
	if err != nil {
		return nil, fmt.Errorf("failed to get tree for commit %s: %v", toCommitHash, err)
	}

	changes, err := fromTree.Diff(toTree)
	if err != nil {
		return nil, fmt.Errorf("failed to diff trees: %v", err)
	}

	var changedFiles []string
	for _, change := range changes {
		// We care about both From (deleted/modified) and To (added/modified)
		// But mostly we just need the path to know which module is affected.
		// If a file is deleted, we still want to re-analyze the module (maybe it's gone, or maybe just a file in it).
		// Actually if a file is renamed, it shows as From and To.

		var path string
		if change.To.Name != "" {
			path = change.To.Name
		} else if change.From.Name != "" {
			path = change.From.Name
		}

		if path != "" {
			changedFiles = append(changedFiles, path)
		}
	}

	// Also check for renames which might have different From and To names?
	// go-git Diff returns a Change object which has From and To ChangeEntry.
	// If it's a rename, From.Name != To.Name. We should probably add both if they are different?
	// But usually we just need to know "something changed here".
	// Let's stick to the simple logic above for now.

	return changedFiles, nil
}
