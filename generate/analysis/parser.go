package analysis

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/NealST/repo2skills/generate/model"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/golang"
	"github.com/smacker/go-tree-sitter/typescript/typescript"
)

// ParseModules performs the Source Code Parsing (Stage 3).
func ParseModules(modules []*model.Module) error {
	for _, mod := range modules {
		for _, file := range mod.Files {
			symbols, err := parseFile(file)
			if err != nil {
				fmt.Printf("Error parsing file %s: %v\n", file, err)
				continue
			}
			mod.Symbols = append(mod.Symbols, symbols...)
		}
	}
	return nil
}

func parseFile(filePath string) ([]*model.SourceSymbol, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	ext := filepath.Ext(filePath)
	var lang *sitter.Language

	switch ext {
	case ".go":
		lang = golang.GetLanguage()
	case ".ts", ".tsx":
		lang = typescript.GetLanguage()
	default:
		return nil, nil // Skip unsupported files
	}

	parser := sitter.NewParser()
	parser.SetLanguage(lang)

	tree, err := parser.ParseCtx(context.Background(), nil, content)
	if err != nil {
		return nil, err
	}
	root := tree.RootNode()

	var symbols []*model.SourceSymbol

	if ext == ".go" {
		symbols = extractGoSymbols(root, content, filePath)
	} else {
		symbols = extractTSSymbols(root, content, filePath)
	}

	return symbols, nil
}

func extractGoSymbols(root *sitter.Node, content []byte, filePath string) []*model.SourceSymbol {
	var symbols []*model.SourceSymbol

	// Query for structs, interfaces, functions
	// (type_declaration (type_spec name: (type_identifier) @name type: (struct_type)))
	// (type_declaration (type_spec name: (type_identifier) @name type: (interface_type)))
	// (function_declaration name: (identifier) @name)
	// (method_declaration name: (field_identifier) @name)

	count := root.NamedChildCount()
	for i := uint32(0); i < count; i++ {
		node := root.NamedChild(int(i))

		if node.Type() == "function_declaration" {
			nameNode := node.ChildByFieldName("name")
			if nameNode != nil {
				symbols = append(symbols, &model.SourceSymbol{
					Name:       nameNode.Content(content),
					Type:       "function",
					FilePath:   filePath,
					LineNumber: int(node.StartPoint().Row) + 1,
					Signature:  getSignature(node, content),
				})
			}
		} else if node.Type() == "type_declaration" {
			// type_declaration can have multiple specs, but usually one
			spec := node.NamedChild(0)
			if spec != nil && spec.Type() == "type_spec" {
				nameNode := spec.ChildByFieldName("name")
				typeNode := spec.ChildByFieldName("type")

				symType := "type"
				if typeNode != nil {
					if typeNode.Type() == "struct_type" {
						symType = "struct"
					} else if typeNode.Type() == "interface_type" {
						symType = "interface"
					}
				}

				if nameNode != nil {
					symbols = append(symbols, &model.SourceSymbol{
						Name:       nameNode.Content(content),
						Type:       symType,
						FilePath:   filePath,
						LineNumber: int(node.StartPoint().Row) + 1,
						Signature:  getSignature(node, content),
					})
				}
			}
		}
	}
	return symbols
}

func extractTSSymbols(root *sitter.Node, content []byte, filePath string) []*model.SourceSymbol {
	var symbols []*model.SourceSymbol

	count := root.NamedChildCount()
	for i := uint32(0); i < count; i++ {
		node := root.NamedChild(int(i))

		// Handle export statements wrapping declarations
		if node.Type() == "export_statement" {
			declaration := node.ChildByFieldName("declaration")
			if declaration != nil {
				// It's an export of a declaration
				symbols = append(symbols, extractSymbolsFromNode(declaration, content, filePath)...)
			} else {
				// Check for export clause: export { foo, bar }
				for j := 0; j < int(node.NamedChildCount()); j++ {
					child := node.NamedChild(j)
					if child.Type() == "export_clause" {
						symbols = append(symbols, extractSymbolsFromExportClause(child, content, filePath)...)
					}
				}
			}
		} else {
			// Top-level declarations
			symbols = append(symbols, extractSymbolsFromNode(node, content, filePath)...)
		}
	}
	return symbols
}

func extractSymbolsFromNode(node *sitter.Node, content []byte, filePath string) []*model.SourceSymbol {
	var symbols []*model.SourceSymbol

	switch node.Type() {
	case "class_declaration", "interface_declaration", "function_declaration":
		nameNode := node.ChildByFieldName("name")
		if nameNode != nil {
			symType := "function"
			if node.Type() == "class_declaration" {
				symType = "class"
			} else if node.Type() == "interface_declaration" {
				symType = "interface"
			}

			symbols = append(symbols, &model.SourceSymbol{
				Name:       nameNode.Content(content),
				Type:       symType,
				FilePath:   filePath,
				LineNumber: int(node.StartPoint().Row) + 1,
				Signature:  getSignature(node, content),
			})
		}
	case "lexical_declaration", "variable_declaration":
		// const x = ..., let y = ..., var z = ...
		// Can have multiple declarators: const a = 1, b = 2;
		count := node.NamedChildCount()
		for i := uint32(0); i < count; i++ {
			declarator := node.NamedChild(int(i))
			if declarator.Type() == "variable_declarator" {
				nameNode := declarator.ChildByFieldName("name")
				if nameNode != nil {
					symbols = append(symbols, &model.SourceSymbol{
						Name:       nameNode.Content(content),
						Type:       "variable",
						FilePath:   filePath,
						LineNumber: int(declarator.StartPoint().Row) + 1,
						Signature:  getSignature(node, content), // Use the whole declaration line as signature
					})
				}
			}
		}
	case "type_alias_declaration":
		nameNode := node.ChildByFieldName("name")
		if nameNode != nil {
			symbols = append(symbols, &model.SourceSymbol{
				Name:       nameNode.Content(content),
				Type:       "type",
				FilePath:   filePath,
				LineNumber: int(node.StartPoint().Row) + 1,
				Signature:  getSignature(node, content),
			})
		}
	}
	return symbols
}

func extractSymbolsFromExportClause(node *sitter.Node, content []byte, filePath string) []*model.SourceSymbol {
	var symbols []*model.SourceSymbol
	count := node.NamedChildCount()
	for i := uint32(0); i < count; i++ {
		specifier := node.NamedChild(int(i))
		if specifier.Type() == "export_specifier" {
			nameNode := specifier.ChildByFieldName("name")
			if nameNode != nil {
				symbols = append(symbols, &model.SourceSymbol{
					Name:       nameNode.Content(content),
					Type:       "export",
					FilePath:   filePath,
					LineNumber: int(specifier.StartPoint().Row) + 1,
					Signature:  fmt.Sprintf("export { %s }", nameNode.Content(content)),
				})
			}
		}
	}
	return symbols
}

func getSignature(node *sitter.Node, content []byte) string {
	// Simple signature extraction: first line of the node
	startByte := node.StartByte()
	endByte := node.EndByte()
	nodeContent := string(content[startByte:endByte])

	if idx := strings.Index(nodeContent, "{"); idx != -1 {
		return strings.TrimSpace(nodeContent[:idx])
	}
	if idx := strings.Index(nodeContent, "\n"); idx != -1 {
		return strings.TrimSpace(nodeContent[:idx])
	}
	return strings.TrimSpace(nodeContent)
}
