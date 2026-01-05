package package_json

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tidwall/gjson"
)

func TestGeneratePackageJsonMarkdown_CustomScope(t *testing.T) {
	tmpDir := t.TempDir()

	// 1. Create package.json
	pkgJsonContent := `{
  "name": "test-app-custom",
  "version": "0.0.1",
  "dependencies": {
    "@custom/lib": "^1.0.0",
    "@other/lib": "^1.0.0"
  }
}`
	if err := os.WriteFile(filepath.Join(tmpDir, "package.json"), []byte(pkgJsonContent), 0644); err != nil {
		t.Fatal(err)
	}

	// 2. Create node_modules for @custom/lib
	customLibDir := filepath.Join(tmpDir, "node_modules", "@custom", "lib")
	if err := os.MkdirAll(customLibDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(customLibDir, "package.json"), []byte(`{"name": "@custom/lib", "types": "index.d.ts"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(customLibDir, "index.d.ts"), []byte(`export function customFunc(): void;`), 0644); err != nil {
		t.Fatal(err)
	}

	// 3. Create node_modules for @other/lib (should be ignored as not matching scope)
	otherLibDir := filepath.Join(tmpDir, "node_modules", "@other", "lib")
	if err := os.MkdirAll(otherLibDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(otherLibDir, "package.json"), []byte(`{"name": "@other/lib"}`), 0644); err != nil {
		t.Fatal(err)
	}

	// 4. Run GeneratePackageJsonMarkdown with scope "@custom"
	pkgJson := gjson.Parse(pkgJsonContent)
	output := generatePackageJsonMarkdown(pkgJson, tmpDir, "@custom")

	// 5. Verify Output
	// @custom/lib should be listed WITH link
	if !strings.Contains(output, "- **@custom/lib**: `^1.0.0`") {
		t.Errorf("Expected @custom/lib to be listed, got:\n%s", output)
	}
	if !strings.Contains(output, "dependencies/@custom_lib.md") {
		t.Errorf("Expected link for @custom/lib, got:\n%s", output)
	}

	// @other/lib should be listed WITHOUT link
	if !strings.Contains(output, "- **@other/lib**: `^1.0.0`") {
		t.Errorf("Expected @other/lib to be listed, got:\n%s", output)
	}
	if strings.Contains(output, "dependencies/@other_lib.md") {
		t.Errorf("Expected NO link for @other/lib, got:\n%s", output)
	}

	// 6. Verify File System
	customMdPath := filepath.Join(tmpDir, "reposkills/configuration/dependencies/@custom_lib.md")
	if _, err := os.Stat(customMdPath); os.IsNotExist(err) {
		t.Errorf("Expected @custom_lib.md to exist")
	} else {
		content, _ := os.ReadFile(customMdPath)
		strContent := string(content)
		if !strings.Contains(strContent, "export function customFunc") {
			t.Errorf("Expected extracted exports in custom markdown")
		}
	}

	otherMdPath := filepath.Join(tmpDir, "reposkills/configuration/dependencies/@other_lib.md")
	if _, err := os.Stat(otherMdPath); !os.IsNotExist(err) {
		t.Errorf("Expected @other_lib.md NOT to exist")
	}
}
