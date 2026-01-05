package package_json

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tidwall/gjson"
)

func TestGeneratePackageJsonMarkdown_Workspaces(t *testing.T) {
	tmpDir := t.TempDir()

	// 1. Create root package.json with workspaces
	pkgJsonContent := `{
  "name": "monorepo-root",
  "version": "0.0.0",
  "private": true,
  "workspaces": [
    "packages/*"
  ]
}`
	if err := os.WriteFile(filepath.Join(tmpDir, "package.json"), []byte(pkgJsonContent), 0644); err != nil {
		t.Fatal(err)
	}

	// 2. Create packages directory
	packagesDir := filepath.Join(tmpDir, "packages")
	if err := os.Mkdir(packagesDir, 0755); err != nil {
		t.Fatal(err)
	}

	// 3. Create package-a
	pkgADir := filepath.Join(packagesDir, "pkg-a")
	if err := os.Mkdir(pkgADir, 0755); err != nil {
		t.Fatal(err)
	}
	pkgAContent := `{
  "name": "@monorepo/pkg-a",
  "version": "1.0.0",
  "description": "Package A description"
}`
	if err := os.WriteFile(filepath.Join(pkgADir, "package.json"), []byte(pkgAContent), 0644); err != nil {
		t.Fatal(err)
	}

	// 4. Create package-b (private)
	pkgBDir := filepath.Join(packagesDir, "pkg-b")
	if err := os.Mkdir(pkgBDir, 0755); err != nil {
		t.Fatal(err)
	}
	pkgBContent := `{
  "name": "@monorepo/pkg-b",
  "version": "0.1.0",
  "private": true,
  "description": "Package B description"
}`
	if err := os.WriteFile(filepath.Join(pkgBDir, "package.json"), []byte(pkgBContent), 0644); err != nil {
		t.Fatal(err)
	}

	// 5. Run GeneratePackageJsonMarkdown
	pkgJson := gjson.Parse(pkgJsonContent)
	output := generatePackageJsonMarkdown(pkgJson, tmpDir, "")

	// 6. Verify Output
	if !strings.Contains(output, "## Workspaces") {
		t.Errorf("Expected Workspaces section, got:\n%s", output)
	}
	if !strings.Contains(output, "This project manages multiple packages (monorepo)") {
		t.Errorf("Expected monorepo description, got:\n%s", output)
	}

	// Check Package A
	if !strings.Contains(output, "- **@monorepo/pkg-a** (`1.0.0`): `packages/pkg-a` - Package A description") {
		t.Errorf("Expected pkg-a entry, got:\n%s", output)
	}

	// Check Package B (private)
	if !strings.Contains(output, "- **@monorepo/pkg-b** (`0.1.0`) 🔒: `packages/pkg-b` - Package B description") {
		t.Errorf("Expected pkg-b entry with lock icon, got:\n%s", output)
	}
}

func TestGeneratePackageJsonMarkdown_WorkspacesObjectFormat(t *testing.T) {
	tmpDir := t.TempDir()

	// 1. Create root package.json with workspaces object format
	pkgJsonContent := `{
  "name": "monorepo-root-obj",
  "workspaces": {
    "packages": ["libs/*"]
  }
}`
	if err := os.WriteFile(filepath.Join(tmpDir, "package.json"), []byte(pkgJsonContent), 0644); err != nil {
		t.Fatal(err)
	}

	// 2. Create libs directory
	libsDir := filepath.Join(tmpDir, "libs")
	if err := os.Mkdir(libsDir, 0755); err != nil {
		t.Fatal(err)
	}

	// 3. Create lib-x
	libXDir := filepath.Join(libsDir, "lib-x")
	if err := os.Mkdir(libXDir, 0755); err != nil {
		t.Fatal(err)
	}
	libXContent := `{"name": "lib-x", "version": "2.0.0"}`
	if err := os.WriteFile(filepath.Join(libXDir, "package.json"), []byte(libXContent), 0644); err != nil {
		t.Fatal(err)
	}

	// 4. Run GeneratePackageJsonMarkdown
	pkgJson := gjson.Parse(pkgJsonContent)
	output := generatePackageJsonMarkdown(pkgJson, tmpDir, "")

	// 5. Verify Output
	if !strings.Contains(output, "## Workspaces") {
		t.Errorf("Expected Workspaces section, got:\n%s", output)
	}
	if !strings.Contains(output, "- **lib-x** (`2.0.0`): `libs/lib-x`") {
		t.Errorf("Expected lib-x entry, got:\n%s", output)
	}
}
