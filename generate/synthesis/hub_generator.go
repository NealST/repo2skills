package synthesis

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/NealST/repo2skills/generate/model"
)

// GenerateHub generates the PROJECT_SKILLS.md file.
func GenerateHub(ctx *model.ProjectContext, modules []*model.Module) error {
	var sb strings.Builder

	// 1. Front Matter
	sb.WriteString("---\n")
	sb.WriteString(fmt.Sprintf("name: %s\n", ctx.Name))
	sb.WriteString(fmt.Sprintf("description: Skills documentation for %s\n", ctx.Name))
	sb.WriteString("---\n\n")

	// Header
	sb.WriteString(fmt.Sprintf("# 🧠 Repo Skills: %s\n\n", ctx.Name))
	sb.WriteString(fmt.Sprintf("> Generated at: %s\n\n", time.Now().Format(time.RFC3339)))

	// 2. Persona
	sb.WriteString("## 1. Persona\n")
	sb.WriteString(fmt.Sprintf("You are an expert developer working on the `%s` project. ", ctx.Name))
	sb.WriteString(fmt.Sprintf("This project is a %s application using %s. ", ctx.Language, ctx.Framework))
	sb.WriteString("Your goal is to write high-quality, maintainable code that adheres to the project's standards and architecture.\n\n")

	// 3. Dos and Don'ts
	sb.WriteString("## 2. Dos and Don'ts\n")
	sb.WriteString("### Dos\n")
	sb.WriteString("- **Follow the Architecture:** Respect the module boundaries and dependency rules defined in the Architecture Map.\n")
	sb.WriteString("- **Use Existing Patterns:** Reuse existing components, utilities, and patterns found in the codebase.\n")
	sb.WriteString("- **Write Tests:** Ensure all new logic is covered by tests.\n")
	sb.WriteString("- **Keep it Simple:** Prefer simple, readable solutions over complex ones.\n")
	sb.WriteString("\n")
	sb.WriteString("### Don'ts\n")
	sb.WriteString("- **Don't Break Boundaries:** Do not import internal modules from other domains unless explicitly allowed.\n")
	sb.WriteString("- **Don't Introduce New Dependencies:** Avoid adding new external dependencies without approval.\n")
	sb.WriteString("- **Don't Ignore Errors:** Handle errors gracefully and log them appropriately.\n")
	sb.WriteString("\n")

	// 4. Project Directory Structure
	sb.WriteString("## 3. Project Directory Structure\n")
	tree, err := GenerateDirectoryTree(ctx.RootPath)
	if err != nil {
		sb.WriteString(fmt.Sprintf("> Error generating tree: %v\n", err))
	} else {
		sb.WriteString(tree)
	}
	sb.WriteString("\n")

	// 5. Tech Stack & Code Style
	sb.WriteString("## 4. Tech Stack & Code Style\n")
	sb.WriteString(fmt.Sprintf("*   **Language:** %s\n", ctx.Language))
	sb.WriteString(fmt.Sprintf("*   **Framework:** %s\n", ctx.Framework))
	sb.WriteString(fmt.Sprintf("*   **Build Tool:** %s\n", ctx.BuildTool))
	sb.WriteString("\n")

	// Global Dependencies (Merged here)
	if len(ctx.Dependencies) > 0 {
		sb.WriteString("### Key Dependencies\n")
		count := 0
		for _, dep := range ctx.Dependencies {
			if dep.Type == "production" {
				sb.WriteString(fmt.Sprintf("*   **%s:** `%s`\n", dep.Name, dep.Version))
				count++
				if count >= 10 {
					sb.WriteString("*   ... (and more)\n")
					break
				}
			}
		}
		sb.WriteString("\n")
	}

	// 6. Commands
	sb.WriteString("## 5. Commands\n")
	sb.WriteString("Use the following commands for development workflows:\n\n")
	if ctx.BuildTool == "go" {
		sb.WriteString("*   **Run:** `go run .`\n")
		sb.WriteString("*   **Test:** `go test ./...`\n")
		sb.WriteString("*   **Build:** `go build .`\n")
		sb.WriteString("*   **Format:** `go fmt ./...`\n")
	} else if ctx.BuildTool == "pnpm" || ctx.BuildTool == "npm" || ctx.BuildTool == "yarn" {
		sb.WriteString(fmt.Sprintf("*   **Install:** `%s install`\n", ctx.BuildTool))
		sb.WriteString(fmt.Sprintf("*   **Dev:** `%s run dev`\n", ctx.BuildTool))
		sb.WriteString(fmt.Sprintf("*   **Build:** `%s run build`\n", ctx.BuildTool))
		sb.WriteString(fmt.Sprintf("*   **Test:** `%s run test`\n", ctx.BuildTool))
		sb.WriteString(fmt.Sprintf("*   **Lint:** `%s run lint`\n", ctx.BuildTool))
	}

	if len(ctx.EnvVars) > 0 {
		sb.WriteString("\n### Environment Variables\n")
		for _, env := range ctx.EnvVars {
			sb.WriteString(fmt.Sprintf("*   `%s`\n", env))
		}
	}
	sb.WriteString("\n")

	// 7. Git Workflow
	sb.WriteString("## 6. Git Workflow\n")
	sb.WriteString("*   **Commit Messages:** Follow the Conventional Commits specification (e.g., `feat: add new feature`, `fix: resolve bug`).\n")
	sb.WriteString("*   **Branches:** Use feature branches (e.g., `feat/new-feature`) and create Pull Requests for review.\n")
	sb.WriteString("*   **Review:** Ensure all CI checks pass before merging.\n")
	sb.WriteString("\n")

	// 8. Architecture Map
	sb.WriteString("## 7. Architecture Map\n")
	sb.WriteString("> *Derived from Directory Structure & Framework Analysis*\n\n")

	// Group modules by type
	grouped := make(map[string][]*model.Module)
	for _, mod := range modules {
		grouped[mod.Type] = append(grouped[mod.Type], mod)
	}

	// Entry Points
	if entries, ok := grouped["entry"]; ok {
		sb.WriteString("### 🚀 Entry Points\n")
		for _, mod := range entries {
			sb.WriteString(fmt.Sprintf("*   **%s:** `%s`\n", mod.Name, mod.Path))
			sb.WriteString(fmt.Sprintf("    *   *Context:* Refer to [%s Skills](./skills/%s.md)\n", mod.Name, mod.Name))
		}
		sb.WriteString("\n")
	}
	if routes, ok := grouped["route"]; ok {
		sb.WriteString("### 🚀 Routes (Entry Points)\n")
		for _, mod := range routes {
			sb.WriteString(fmt.Sprintf("*   **%s:** `%s`\n", mod.Name, mod.Path))
			sb.WriteString(fmt.Sprintf("    *   *Context:* Refer to [%s Skills](./skills/%s.md)\n", mod.Name, mod.Name))
		}
		sb.WriteString("\n")
	}

	// Core Logic
	sb.WriteString("### 🧠 Core Logic (Internal)\n")
	for _, t := range []string{"domain", "feature"} {
		if mods, ok := grouped[t]; ok {
			for _, mod := range mods {
				sb.WriteString(fmt.Sprintf("*   **%s Module:** `%s`\n", mod.Name, mod.Path))
				sb.WriteString(fmt.Sprintf("    *   *Context:* Refer to [%s Skills](./skills/%s.md)\n", mod.Name, mod.Name))
			}
		}
	}
	sb.WriteString("\n")

	// Infrastructure & Utils
	sb.WriteString("### 🛠 Infrastructure & Utils\n")
	for _, t := range []string{"infrastructure", "utils", "component"} {
		if mods, ok := grouped[t]; ok {
			for _, mod := range mods {
				sb.WriteString(fmt.Sprintf("*   **%s:** `%s`\n", mod.Name, mod.Path))
				sb.WriteString(fmt.Sprintf("    *   *Context:* Refer to [%s Skills](./skills/%s.md)\n", mod.Name, mod.Name))
			}
		}
	}
	sb.WriteString("\n")

	// 9. Boundaries
	sb.WriteString("## 8. Boundaries\n")
	sb.WriteString("The following directories and files should generally **NOT** be modified by AI agents unless explicitly instructed:\n")
	sb.WriteString("*   `node_modules/` or `vendor/`: Managed by package managers.\n")
	sb.WriteString("*   `.git/`: Git metadata.\n")
	sb.WriteString("*   `dist/` or `build/`: Build artifacts.\n")
	sb.WriteString("*   `go.sum` or `yarn.lock` / `package-lock.json`: Auto-generated lock files.\n")
	sb.WriteString("\n")

	// 10. Configuration
	sb.WriteString("## 9. Configuration\n")
	sb.WriteString("> *Auto-generated configuration skills*\n\n")

	if _, err := os.Stat(filepath.Join(ctx.RootPath, "package.json")); err == nil {
		sb.WriteString("*   **package.json:** [Configuration](./configuration/package.json.md)\n")
	}
	if _, err := os.Stat(filepath.Join(ctx.RootPath, "tsconfig.json")); err == nil {
		sb.WriteString("*   **tsconfig.json:** [Configuration](./configuration/tsconfig.json.md)\n")
	}
	sb.WriteString("\n")

	// Write file to reposkills/PROJECT_SKILLS.md
	outputDir := filepath.Join(ctx.RootPath, "reposkills")
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return err
	}
	outputPath := filepath.Join(outputDir, "PROJECT_SKILLS.md")
	return os.WriteFile(outputPath, []byte(sb.String()), 0644)
}
