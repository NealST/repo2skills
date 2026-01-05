package analysis

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseFile_TypeScript(t *testing.T) {
	// Create a temporary TS file
	content := `
export const myConst = 1;
export let myLet = 2;
export var myVar = 3;

export function myFunction() {}

export class MyClass {}

export interface MyInterface {}

type MyType = string;

export default class DefaultClass {}

const privateConst = 10;

export { privateConst };
`
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.ts")
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to write temp file: %v", err)
	}

	// Parse the file
	symbols, err := parseFile(tmpFile)
	if err != nil {
		t.Fatalf("parseFile failed: %v", err)
	}

	// Verify symbols
	expectedSymbols := map[string]string{
		"myConst":      "variable",
		"myLet":        "variable",
		"myVar":        "variable",
		"myFunction":   "function",
		"MyClass":      "class",
		"MyInterface":  "interface",
		"MyType":       "type",
		"DefaultClass": "class",  // export default class
		"privateConst": "export", // export { privateConst }
	}

	foundSymbols := make(map[string]string)
	for _, sym := range symbols {
		foundSymbols[sym.Name] = sym.Type
	}

	for name, type_ := range expectedSymbols {
		if foundType, ok := foundSymbols[name]; !ok {
			t.Errorf("Symbol %s not found", name)
		} else if foundType != type_ {
			t.Errorf("Symbol %s has type %s, expected %s", name, foundType, type_)
		}
	}
}
