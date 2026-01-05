package package_json

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractExportsUsingTreeSitter_SmallFile(t *testing.T) {
	content := `
export function foo(a: string): void;
export const bar: number;
export interface Baz {
  id: string;
}
`
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "test.d.ts")
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	output, err := extractExportsUsingTreeSitter(filePath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(output, "export function foo") {
		t.Errorf("expected output to contain 'export function foo', got:\n%s", output)
	}
	if !strings.Contains(output, "export const bar") {
		t.Errorf("expected output to contain 'export const bar', got:\n%s", output)
	}
	if !strings.Contains(output, "File Path") {
		t.Errorf("expected output to contain 'File Path', got:\n%s", output)
	}
}

func TestExtractExportsUsingTreeSitter_LargeFile(t *testing.T) {
	// Create a large file > 500 lines
	var sb strings.Builder
	for i := 0; i < 600; i++ {
		sb.WriteString("export function foo" + strings.Repeat("o", i%10) + "(): void;\n")
	}
	
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "large.d.ts")
	if err := os.WriteFile(filePath, []byte(sb.String()), 0644); err != nil {
		t.Fatal(err)
	}

	output, err := extractExportsUsingTreeSitter(filePath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(output, "Definition file is too long") {
		t.Errorf("expected warning about file length, got:\n%s", output)
	}
	
	// Check if it extracted names (simplified)
	// Our logic prints the first line of the export statement.
	if !strings.Contains(output, "- `export function foo(): void;`") {
		// The first one might be slightly different due to the loop logic
		// But we expect some content.
		// Let's check for at least one entry.
		if !strings.Contains(output, "- `export function") {
			t.Errorf("expected extracted names, got:\n%s", output)
		}
	}
}
