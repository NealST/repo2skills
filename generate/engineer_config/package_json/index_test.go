package package_json

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tidwall/gjson"
)

func TestGeneratePackageJsonMarkdown_DependencyFiltering(t *testing.T) {
	tmpDir := t.TempDir()

	// 1. Create package.json
	pkgJsonContent := `{
  "name": "test-app",
  "version": "0.0.1",
  "dependencies": {
    "react": "^18.0.0",
    "@ali/private-lib": "^1.0.0"
  }
}`
	if err := os.WriteFile(filepath.Join(tmpDir, "package.json"), []byte(pkgJsonContent), 0644); err != nil {
		t.Fatal(err)
	}

	// 2. Create node_modules for @ali/private-lib (needed for processAliDependency)
	aliLibDir := filepath.Join(tmpDir, "node_modules", "@ali", "private-lib")
	if err := os.MkdirAll(aliLibDir, 0755); err != nil {
		t.Fatal(err)
	}
	// Create package.json for the lib
	if err := os.WriteFile(filepath.Join(aliLibDir, "package.json"), []byte(`{"name": "@ali/private-lib", "types": "index.d.ts"}`), 0644); err != nil {
		t.Fatal(err)
	}
	// Create index.d.ts
	if err := os.WriteFile(filepath.Join(aliLibDir, "index.d.ts"), []byte(`export function secret(): void;`), 0644); err != nil {
		t.Fatal(err)
	}

	// 3. Create node_modules for react (to avoid "not found" error if we were checking, but writeDependencyItemSkill is not called for it, so maybe not needed?
	// Wait, writeDependencyItemSkill is NOT called for react. So we don't need to create it.
	// But getLockedVersion might look for it? No, getLockedVersion looks in lockfile.
	// If no lockfile, it returns empty string. That's fine.

	// 4. Run GeneratePackageJsonMarkdown
	pkgJson := gjson.Parse(pkgJsonContent)
	output := generatePackageJsonMarkdown(pkgJson, tmpDir, "@ali")

	// 5. Verify Output
	// React should be listed but NO link
	if !strings.Contains(output, "- **react**: `^18.0.0`") {
		t.Errorf("Expected react to be listed, got:\n%s", output)
	}
	if strings.Contains(output, "dependencies/react.md") {
		t.Errorf("Expected NO link for react, got:\n%s", output)
	}

	// @ali/private-lib should be listed WITH link
	if !strings.Contains(output, "- **@ali/private-lib**: `^1.0.0`") {
		t.Errorf("Expected @ali/private-lib to be listed, got:\n%s", output)
	}
	if !strings.Contains(output, "dependencies/@ali_private-lib.md") {
		t.Errorf("Expected link for @ali/private-lib, got:\n%s", output)
	}

	// 6. Verify File System
	reactMdPath := filepath.Join(tmpDir, "reposkills/configuration/dependencies/react.md")
	if _, err := os.Stat(reactMdPath); !os.IsNotExist(err) {
		t.Errorf("Expected react.md NOT to exist")
	}

	aliMdPath := filepath.Join(tmpDir, "reposkills/configuration/dependencies/@ali_private-lib.md")
	if _, err := os.Stat(aliMdPath); os.IsNotExist(err) {
		t.Errorf("Expected @ali_private-lib.md to exist")
	} else {
		// Verify content of aliMdPath
		content, _ := os.ReadFile(aliMdPath)
		strContent := string(content)
		if !strings.Contains(strContent, "export function secret") {
			t.Errorf("Expected extracted exports in ali markdown")
		}
		if !strings.Contains(strContent, "Need more details?") {
			t.Errorf("Expected guidance section in ali markdown")
		}
		if strings.Contains(strContent, "README") && !strings.Contains(strContent, "read_file") {
			// We removed README content, but we added "read_file...README.md" in the guidance.
			// So "README" string will exist.
			// Let's check if actual README content is there?
			// We didn't create a README for the lib, so if it tried to read it, it would fail or be empty.
			// But the code shouldn't try to read it anymore.
		}
	}
}
