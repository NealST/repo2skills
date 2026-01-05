package package_json

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/typescript/typescript"
)

// isInternalPackage checks if the package name starts with the configured scope
func isInternalPackage(depName, scope string) bool {
	if scope == "" {
		return false
	}
	return strings.HasPrefix(depName, scope)
}

// findDTSFile looks for the .d.ts file for the given package
func findDTSFile(repoPath, depName string) (string, error) {
	depDirPath := filepath.Join(repoPath, "node_modules", depName)

	// Check package.json for "types" or "typings"
	pkgJsonPath := filepath.Join(depDirPath, "package.json")
	if _, err := os.Stat(pkgJsonPath); err == nil {
		// Simple string search to avoid full json parse overhead if possible,
		// but gjson is available and safer.
		// We already have getPackageJsonInfo in package_json.go but it takes repoPath.
		// Let's use it if we can or just parse here.
		// Since we are in the same package, we can use getPackageJsonInfo(depDirPath)
		if pkgJson, err := getPackageJsonInfo(depDirPath); err == nil {
			if types := pkgJson.Get("types").String(); types != "" {
				return filepath.Join(depDirPath, types), nil
			}
			if typings := pkgJson.Get("typings").String(); typings != "" {
				return filepath.Join(depDirPath, typings), nil
			}
		}
	}

	// Default to index.d.ts
	indexDTS := filepath.Join(depDirPath, "index.d.ts")
	if _, err := os.Stat(indexDTS); err == nil {
		return indexDTS, nil
	}

	return "", fmt.Errorf("no .d.ts file found for %s", depName)
}

// extractExportsUsingTreeSitter extracts top-level exports.
// If file lines > 500, it returns a simplified list of function names.
func extractExportsUsingTreeSitter(filePath string) (string, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}

	lineCount := 0
	scanner := bufio.NewScanner(strings.NewReader(string(content)))
	for scanner.Scan() {
		lineCount++
	}

	// If > 500 lines, we use a simplified extraction (names only)
	// If <= 500 lines, we might want to show more details, but the requirement says
	// "Use Tree-sitter to extract top-level export declarations".
	// Let's try to extract the full export statements for small files,
	// and only names for large files.

	parser := sitter.NewParser()
	parser.SetLanguage(typescript.GetLanguage())

	tree, err := parser.ParseCtx(context.Background(), nil, content)
	if err != nil {
		return "", err
	}
	root := tree.RootNode()

	var sb strings.Builder

	if lineCount > 500 {
		sb.WriteString(fmt.Sprintf("> **Note**: Definition file is too long (%d lines). Showing extracted function/export names only.\n\n", lineCount))

		// Query for exported identifiers
		// This is a simplified query.
		// (export_statement declaration: (function_declaration name: (identifier) @name))
		// (export_statement declaration: (variable_declaration (variable_declarator name: (identifier) @name)))
		// (export_statement declaration: (interface_declaration name: (type_identifier) @name))
		// (export_statement declaration: (type_alias_declaration name: (type_identifier) @name))
		// (export_statement declaration: (class_declaration name: (type_identifier) @name))

		// We can iterate over children of root and check if they are export_statement
		count := root.NamedChildCount()
		for i := uint32(0); i < count; i++ {
			node := root.NamedChild(int(i))
			if node.Type() == "export_statement" {
				// Get the declaration
				// The structure of export_statement usually contains a declaration child
				// or it might be `export { foo }`

				// Let's just grab the text of the "name" part if possible, or the whole signature line?
				// For simplicity in "names only" mode, let's try to find the identifier.

				// A simple heuristic: print the first line of the export statement?
				// Or use a query.

				// Let's try to just print the "signature" or "header" of the export.
				// For a function: "export function foo(a: string): void"
				// For a class: "export class Bar"

				// Given the complexity of TS grammar, maybe just printing the first line of the node is a good approximation for "names/signatures".

				startByte := node.StartByte()
				endByte := node.EndByte()
				nodeContent := string(content[startByte:endByte])

				// Take the first line of the node content
				if idx := strings.Index(nodeContent, "\n"); idx != -1 {
					sb.WriteString(fmt.Sprintf("- `%s`\n", strings.TrimSpace(nodeContent[:idx])))
				} else {
					sb.WriteString(fmt.Sprintf("- `%s`\n", strings.TrimSpace(nodeContent)))
				}
			}
		}

		sb.WriteString("\n> Definition too long, please read as needed.\n")

	} else {
		// For small files, we extract the full export statements.
		// We can just concatenate the text of all export_statement nodes.

		count := root.NamedChildCount()
		for i := uint32(0); i < count; i++ {
			node := root.NamedChild(int(i))
			if node.Type() == "export_statement" {
				startByte := node.StartByte()
				endByte := node.EndByte()
				sb.WriteString(string(content[startByte:endByte]))
				sb.WriteString("\n\n")
			}
		}
	}

	// Add Signpost
	sb.WriteString(fmt.Sprintf("\n> **File Path**: %s\n", filePath))

	return sb.String(), nil
}

// processInternalDependency handles the special logic for internal packages
func processInternalDependency(repoPath, depName, scope string) (string, bool) {
	if !isInternalPackage(depName, scope) {
		return "", false
	}

	dtsPath, err := findDTSFile(repoPath, depName)
	if err != nil {
		fmt.Printf("Could not find .d.ts for %s: %v\n", depName, err)
		return "", false
		// Fallback to normal processing? Or return empty string?
		// If we can't find .d.ts, maybe we just don't show the special section.
	}

	extracted, err := extractExportsUsingTreeSitter(dtsPath)
	if err != nil {
		fmt.Printf("Failed to extract exports for %s: %v\n", depName, err)
		return "", false
	}

	return extracted, true
}
