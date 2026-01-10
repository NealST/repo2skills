package reconnaissance

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/NealST/repo2skills/generate/model"

	"github.com/tidwall/gjson"
)

// ParseProjectConfig performs the Global Reconnaissance (Stage 1).
func ParseProjectConfig(rootPath string) (*model.ProjectContext, error) {
	ctx := &model.ProjectContext{
		RootPath:      rootPath,
		Name:          filepath.Base(rootPath),
		ImportAliases: make(map[string]string),
	}

	// 1. Detect Language & Build Tool
	if _, err := os.Stat(filepath.Join(rootPath, "go.mod")); err == nil {
		ctx.Language = "Go"
		ctx.BuildTool = "go"
		// Parse go.mod for module name and dependencies (simplified)
		parseGoMod(ctx, filepath.Join(rootPath, "go.mod"))
	} else if _, err := os.Stat(filepath.Join(rootPath, "package.json")); err == nil {
		ctx.Language = "TypeScript" // Assume TS for modern web apps, refine later
		// Check lock files for build tool
		if _, err := os.Stat(filepath.Join(rootPath, "pnpm-lock.yaml")); err == nil {
			ctx.BuildTool = "pnpm"
		} else if _, err := os.Stat(filepath.Join(rootPath, "yarn.lock")); err == nil {
			ctx.BuildTool = "yarn"
		} else {
			ctx.BuildTool = "npm"
		}
		parsePackageJson(ctx, filepath.Join(rootPath, "package.json"))
		parseTsConfig(ctx, filepath.Join(rootPath, "tsconfig.json"))
	}

	// 2. Detect Framework (Heuristic)
	detectFramework(ctx)

	// 3. Detect Env Vars
	parseEnvExample(ctx, filepath.Join(rootPath, ".env.example"))

	return ctx, nil
}

func parseGoMod(ctx *model.ProjectContext, path string) {
	content, err := os.ReadFile(path)
	if err != nil {
		return
	}
	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			ctx.Name = strings.TrimPrefix(line, "module ")
		}
		// TODO: Parse require blocks for dependencies
	}
}

func parsePackageJson(ctx *model.ProjectContext, path string) {
	content, err := os.ReadFile(path)
	if err != nil {
		return
	}
	if !gjson.ValidBytes(content) {
		return
	}
	res := gjson.ParseBytes(content)

	if name := res.Get("name").String(); name != "" {
		ctx.Name = name
	}

	// Dependencies
	res.Get("dependencies").ForEach(func(key, value gjson.Result) bool {
		ctx.Dependencies = append(ctx.Dependencies, model.Dependency{
			Name:    key.String(),
			Version: value.String(),
			Type:    "production",
		})
		return true
	})
	res.Get("devDependencies").ForEach(func(key, value gjson.Result) bool {
		ctx.Dependencies = append(ctx.Dependencies, model.Dependency{
			Name:    key.String(),
			Version: value.String(),
			Type:    "dev",
		})
		return true
	})
}

func parseTsConfig(ctx *model.ProjectContext, path string) {
	content, err := os.ReadFile(path)
	if err != nil {
		return
	}
	// tsconfig often has comments, need a parser that handles them or strip them.
	// For now, assume standard JSON or use a lenient parser if available.
	// gjson is okay with some comments but not all.

	// Extract paths for aliases
	// "paths": { "@/*": ["./src/*"] }
	res := gjson.ParseBytes(content)
	res.Get("compilerOptions.paths").ForEach(func(key, value gjson.Result) bool {
		alias := key.String()
		// Simple normalization: "@/*" -> "@/": "./src/"
		alias = strings.TrimSuffix(alias, "*")

		paths := value.Array()
		if len(paths) > 0 {
			target := paths[0].String()
			target = strings.TrimSuffix(target, "*")
			ctx.ImportAliases[alias] = target
		}
		return true
	})
}

func detectFramework(ctx *model.ProjectContext) {
	for _, dep := range ctx.Dependencies {
		if dep.Name == "next" {
			ctx.Framework = "Next.js"
			return
		}
		if dep.Name == "react" {
			ctx.Framework = "React"
		}
		if dep.Name == "gin" || strings.Contains(dep.Name, "gin-gonic") {
			ctx.Framework = "Gin"
			return
		}
	}
}

func parseEnvExample(ctx *model.ProjectContext, path string) {
	content, err := os.ReadFile(path)
	if err != nil {
		return
	}
	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) > 0 {
			ctx.EnvVars = append(ctx.EnvVars, parts[0])
		}
	}
}
