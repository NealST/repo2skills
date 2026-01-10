package synthesis

import (
	"fmt"
	"os"
	"path/filepath"
	"github.com/NealST/repo2skills/generate/utils"
	"sort"
	"strings"
)

const (
	MaxTreeDepth   = 3
	MaxFilesPerDir = 20
)

// GenerateDirectoryTree generates a markdown tree structure of the project.
func GenerateDirectoryTree(rootPath string) (string, error) {
	var sb strings.Builder
	sb.WriteString("```\n")
	sb.WriteString(".\n")

	err := generateTreeRecursive(&sb, rootPath, rootPath, 0, "")
	if err != nil {
		return "", err
	}

	sb.WriteString("```\n")
	return sb.String(), nil
}

func generateTreeRecursive(sb *strings.Builder, currentPath, rootPath string, depth int, prefix string) error {
	if depth > MaxTreeDepth {
		return nil
	}

	entries, err := os.ReadDir(currentPath)
	if err != nil {
		return err
	}

	// Filter and sort entries
	var validEntries []os.DirEntry
	for _, entry := range entries {
		name := entry.Name()
		fullPath := filepath.Join(currentPath, name)

		// Check gitignore
		if ignored, _ := utils.IsIgnored(rootPath, fullPath); ignored {
			continue
		}

		// Skip hidden files/dirs (except .github maybe? let's skip all dotfiles for now)
		if strings.HasPrefix(name, ".") {
			continue
		}

		// Blocklist
		if isBlocked(name) {
			continue
		}

		validEntries = append(validEntries, entry)
	}

	// Sort: directories first, then files
	sort.Slice(validEntries, func(i, j int) bool {
		if validEntries[i].IsDir() && !validEntries[j].IsDir() {
			return true
		}
		if !validEntries[i].IsDir() && validEntries[j].IsDir() {
			return false
		}
		return validEntries[i].Name() < validEntries[j].Name()
	})

	count := len(validEntries)
	for i, entry := range validEntries {
		isLast := i == count-1
		name := entry.Name()
		fullPath := filepath.Join(currentPath, name)

		connector := "├── "
		if isLast {
			connector = "└── "
		}

		sb.WriteString(fmt.Sprintf("%s%s%s", prefix, connector, name))

		if entry.IsDir() {
			// Read sub-entries to identify role
			// subEntries, err := os.ReadDir(fullPath)
			// if err == nil {
			// 	role := reconnaissance.IdentifyDirRole(fullPath, subEntries)
			// 	if role != "" {
			// 		sb.WriteString(fmt.Sprintf(" # %s", role))
			// 	}
			// }
		}
		sb.WriteString("\n")

		if entry.IsDir() {
			newPrefix := prefix + "│   "
			if isLast {
				newPrefix = prefix + "    "
			}
			generateTreeRecursive(sb, fullPath, rootPath, depth+1, newPrefix)
		}
	}
	return nil
}

func isBlocked(name string) bool {
	switch name {
	case "node_modules", "dist", "build", "vendor", "__pycache__", "target", "out", ".git", ".idea", ".vscode":
		return true
	}
	return false
}
