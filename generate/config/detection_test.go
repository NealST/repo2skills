package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectInternalScope(t *testing.T) {
	tmpDir := t.TempDir()

	// Case 1: No package.json
	scope, found := detectInternalScope(tmpDir)
	if found {
		t.Errorf("Expected not found, got %s", scope)
	}

	// Case 2: package.json with no scoped deps
	pkgJson1 := `{"dependencies": {"react": "18.0.0"}}`
	os.WriteFile(filepath.Join(tmpDir, "package.json"), []byte(pkgJson1), 0644)
	scope, found = detectInternalScope(tmpDir)
	if found {
		t.Errorf("Expected not found, got %s", scope)
	}

	// Case 3: package.json with scoped dep in dependencies
	pkgJson2 := `{"dependencies": {"@ali/foo": "1.0.0"}}`
	os.WriteFile(filepath.Join(tmpDir, "package.json"), []byte(pkgJson2), 0644)
	scope, found = detectInternalScope(tmpDir)
	if !found || scope != "@ali" {
		t.Errorf("Expected @ali, got %s (found=%v)", scope, found)
	}

	// Case 4: package.json with scoped dep in devDependencies
	pkgJson3 := `{"devDependencies": {"@google/bar": "1.0.0"}}`
	os.WriteFile(filepath.Join(tmpDir, "package.json"), []byte(pkgJson3), 0644)
	scope, found = detectInternalScope(tmpDir)
	if !found || scope != "@google" {
		t.Errorf("Expected @google, got %s (found=%v)", scope, found)
	}
}
