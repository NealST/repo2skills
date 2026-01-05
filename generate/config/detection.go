package config

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/tidwall/gjson"
)

// detectInternalScope attempts to detect an internal package scope (starting with @)
// from the project's package.json dependencies.
func detectInternalScope(repoPath string) (string, bool) {
	packageJsonPath := filepath.Join(repoPath, "package.json")
	if _, err := os.Stat(packageJsonPath); os.IsNotExist(err) {
		return "", false
	}

	content, err := os.ReadFile(packageJsonPath)
	if err != nil {
		return "", false
	}

	if !gjson.ValidBytes(content) {
		return "", false
	}

	pkg := gjson.ParseBytes(content)

	// Check dependencies, devDependencies, peerDependencies
	depTypes := []string{"dependencies", "devDependencies", "peerDependencies"}

	// Map to store potential scopes to count frequency if needed,
	// but for now let's just return the first one that looks like a scope.
	// Or maybe we should look for common ones?
	// The requirement says "detect potential internal scopes (starting with @)".

	for _, depType := range depTypes {
		deps := pkg.Get(depType).Map()
		for depName := range deps {
			if strings.HasPrefix(depName, "@") {
				// Extract scope: @scope/pkg -> @scope
				parts := strings.Split(depName, "/")
				if len(parts) > 1 {
					return parts[0], true
				}
			}
		}
	}

	return "", false
}
