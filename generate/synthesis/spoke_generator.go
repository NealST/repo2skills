package synthesis

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/NealST/repo2skills/generate/llm"
	"github.com/NealST/repo2skills/generate/model"
)

// GenerateSpokes generates the individual skills/*.md files.
func GenerateSpokes(ctx *model.ProjectContext, modules []*model.Module, llmClient llm.Client) error {
	skillsDir := filepath.Join(ctx.RootPath, "reposkills", "skills")
	if err := os.MkdirAll(skillsDir, 0755); err != nil {
		return err
	}

	for _, mod := range modules {
		if err := generateModuleSpoke(skillsDir, mod, llmClient); err != nil {
			fmt.Printf("Failed to generate spoke for %s: %v\n", mod.Name, err)
		}
	}
	return nil
}

func generateModuleSpoke(outputDir string, mod *model.Module, llmClient llm.Client) error {
	var bodySb strings.Builder

	// Header
	bodySb.WriteString(fmt.Sprintf("# 📦 Module: %s\n\n", mod.Name))
	bodySb.WriteString(fmt.Sprintf("> **Path:** `%s`\n", mod.Path))
	bodySb.WriteString(fmt.Sprintf("> **Type:** %s\n\n", mod.Type))

	// Files & Symbols
	bodySb.WriteString("## 📂 Files & Symbols\n\n")

	// Group symbols by file
	files := make(map[string][]*model.SourceSymbol)
	for _, sym := range mod.Symbols {
		files[sym.FilePath] = append(files[sym.FilePath], sym)
	}

	for _, file := range mod.Files {
		// Calculate relative path from reposkills/skills/ to the file
		// reposkills/skills/ -> ../../ -> root
		relFile, _ := filepath.Rel(filepath.Join(outputDir, "..", ".."), file)
		bodySb.WriteString(fmt.Sprintf("### 📄 `%s`\n", filepath.Base(file)))
		bodySb.WriteString(fmt.Sprintf("> Full Path: `%s`\n\n", relFile))

		// Generate AI Description if client is available
		if llmClient != nil {
			content, err := os.ReadFile(file)
			if err == nil {
				// Truncate content to avoid token limits (simple heuristic)
				maxBytes := 2000
				if len(content) > maxBytes {
					content = content[:maxBytes]
				}
				fmt.Printf("      ⏳ Generating AI summary for %s...\n", filepath.Base(file))
				summary, err := llmClient.GenerateSummary(string(content))
				if err == nil {
					bodySb.WriteString(fmt.Sprintf("> **AI Summary:** %s\n\n", summary))
				} else {
					fmt.Printf("      ⚠️ LLM Summary failed for %s: %v\n", filepath.Base(file), err)
				}
			}
		}

		syms := files[file]
		if len(syms) == 0 {
			bodySb.WriteString("*No significant symbols extracted.*\n\n")
			continue
		}

		for _, sym := range syms {
			icon := "🔹"
			if sym.Type == "function" {
				icon = "ƒ"
			} else if sym.Type == "struct" || sym.Type == "class" {
				icon = "🏛"
			} else if sym.Type == "interface" {
				icon = "🔌"
			}

			bodySb.WriteString(fmt.Sprintf("*   **%s %s**\n", icon, sym.Name))
			if sym.Signature != "" {
				bodySb.WriteString(fmt.Sprintf("    *   `%s`\n", sym.Signature))
			}
			bodySb.WriteString(fmt.Sprintf("    *   [Line %d](file://%s#L%d)\n", sym.LineNumber, file, sym.LineNumber))
		}
		bodySb.WriteString("\n")
	}

	// Generate Description
	description := fmt.Sprintf("Spoke module for %s", mod.Name)
	if llmClient != nil {
		fmt.Printf("      ⏳ Generating AI description for module %s...\n", mod.Name)
		// Use the generated body as context for the description
		desc, err := llmClient.GenerateDescription(bodySb.String())
		if err == nil {
			description = desc
		} else {
			fmt.Printf("      ⚠️ LLM Description failed for %s: %v\n", mod.Name, err)
		}
	}

	// Construct Final Content
	var finalSb strings.Builder

	// Front Matter
	finalSb.WriteString("---\n")
	finalSb.WriteString(fmt.Sprintf("name: %s\n", mod.Name))
	finalSb.WriteString(fmt.Sprintf("description: %s\n", description))
	finalSb.WriteString(fmt.Sprintf("path: %s\n", mod.Path))
	finalSb.WriteString(fmt.Sprintf("type: %s\n", mod.Type))
	finalSb.WriteString("---\n\n")

	// Append Body
	finalSb.WriteString(bodySb.String())

	outputPath := filepath.Join(outputDir, fmt.Sprintf("%s.md", mod.Name))
	return os.WriteFile(outputPath, []byte(finalSb.String()), 0644)
}
