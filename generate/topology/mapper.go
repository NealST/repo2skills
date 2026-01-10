package topology

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/NealST/repo2skills/generate/model"
)

// MapArchitecture performs the Architecture Topology (Stage 2).
func MapArchitecture(ctx *model.ProjectContext) ([]*model.Module, error) {
	var modules []*model.Module

	// 1. Identify Source Roots based on context
	sourceRoots := identifySourceRoots(ctx)

	// 2. Walk roots and identify modules
	for _, root := range sourceRoots {
		mods := scanModules(ctx, root)
		modules = append(modules, mods...)
	}

	return modules, nil
}

func identifySourceRoots(ctx *model.ProjectContext) []string {
	// Use ImportAliases to find source roots if available
	var roots []string
	for _, path := range ctx.ImportAliases {
		fullPath := filepath.Join(ctx.RootPath, path)
		if _, err := os.Stat(fullPath); err == nil {
			roots = append(roots, fullPath)
		}
	}

	if len(roots) > 0 {
		return roots
	}

	// Check for 'src' directory
	srcPath := filepath.Join(ctx.RootPath, "src")
	if info, err := os.Stat(srcPath); err == nil && info.IsDir() {
		return []string{srcPath}
	}

	// Default to project root
	return []string{ctx.RootPath}
}

func scanModules(ctx *model.ProjectContext, root string) []*model.Module {
	var modules []*model.Module
	var rootFiles []string

	entries, err := os.ReadDir(root)
	if err != nil {
		return modules
	}

	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") || name == "node_modules" || name == "vendor" {
			continue
		}

		fullPath := filepath.Join(root, name)

		if entry.IsDir() {
			relPath, _ := filepath.Rel(ctx.RootPath, fullPath)
			mod := &model.Module{
				Name:  name,
				Path:  relPath,
				Type:  determineModuleType(ctx, name, relPath),
				Files: collectFiles(fullPath),
			}
			// Only add if it has files
			if len(mod.Files) > 0 {
				modules = append(modules, mod)
			}
		} else {
			// It's a file in the root
			ext := filepath.Ext(name)
			if ext == ".go" || ext == ".ts" || ext == ".tsx" || ext == ".js" || ext == ".jsx" {
				rootFiles = append(rootFiles, fullPath)
			}
		}
	}

	// Create a module for root files if any
	if len(rootFiles) > 0 {
		relPath, _ := filepath.Rel(ctx.RootPath, root)
		modName := filepath.Base(root)
		if relPath == "." {
			modName = "root"
		}

		modules = append(modules, &model.Module{
			Name:  modName,
			Path:  relPath,
			Type:  "entry", // Assume root files are entry points or config
			Files: rootFiles,
		})
	}

	return modules
}

func determineModuleType(ctx *model.ProjectContext, name, relPath string) string {
	// Heuristics based on name and framework
	if ctx.Framework == "Next.js" {
		if strings.Contains(relPath, "app") || strings.Contains(relPath, "pages") {
			return "route"
		}
		if strings.Contains(relPath, "components") {
			return "component"
		}
	}

	switch name {
	case "domain", "core", "logic":
		return "domain"
	case "infra", "infrastructure", "db", "database", "api":
		return "infrastructure"
	case "utils", "common", "helpers", "lib":
		return "utils"
	case "cmd", "main", "generate":
		return "entry"
	default:
		return "feature" // Default to feature module
	}
}

func collectFiles(dirPath string) []string {
	var files []string
	filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() {
			// Filter by extension? For now keep all relevant source files
			ext := filepath.Ext(path)
			if ext == ".go" || ext == ".ts" || ext == ".tsx" || ext == ".js" || ext == ".jsx" {
				files = append(files, path)
			}
		}
		return nil
	})
	return files
}
