package reconnaissance

import (
	"os"
	"path/filepath"
	"strings"
)

type DirRole string

const (
	RoleEntry  DirRole = "🚀 Entry"
	RoleConfig DirRole = "⚙️ Config"
	RoleLogic  DirRole = "🧠 Logic"
	RoleAssets DirRole = "🖼️ Assets"
	RoleTests  DirRole = "🧪 Tests"
	RoleDocs   DirRole = "📚 Docs"
	RoleNone   DirRole = ""
)

// IdentifyDirRole identifies the role of a directory based on its name and contents.
func IdentifyDirRole(path string, entries []os.DirEntry) DirRole {
	name := strings.ToLower(filepath.Base(path))

	// 1. Check Directory Name (Weak Signal)
	// We store this but let file content override it if strong signal is found,
	// or return it if no strong signal is found.
	var nameRole DirRole
	switch name {
	case "cmd", "src", "app", "pages":
		nameRole = RoleEntry
	case "config", "conf", "settings", "configs":
		nameRole = RoleConfig
	case "internal", "pkg", "domain", "services", "controllers", "models", "lib", "utils":
		nameRole = RoleLogic
	case "assets", "static", "public", "images", "icons":
		nameRole = RoleAssets
	case "test", "tests", "e2e", "__tests__":
		nameRole = RoleTests
	case "docs", "spec", "doc":
		nameRole = RoleDocs
	}

	// 2. Check File Content (Strong Signal)
	hasMain := false
	hasConfig := false
	hasLogic := false
	hasTest := false
	hasDoc := false
	hasAsset := false

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		fName := strings.ToLower(entry.Name())
		ext := filepath.Ext(fName)

		// Entry
		if fName == "main.go" || fName == "index.js" || fName == "index.ts" || fName == "app.tsx" || fName == "server.java" {
			hasMain = true
		}

		// Config
		if ext == ".yaml" || ext == ".yml" || ext == ".toml" || ext == ".env" || strings.HasPrefix(fName, ".env") || fName == "config.go" || fName == "settings.py" {
			hasConfig = true
		}

		// Logic
		if strings.HasSuffix(fName, "service.java") || strings.HasSuffix(fName, "controller.go") || strings.HasSuffix(fName, "manager.go") || strings.HasPrefix(fName, "use") { // use*.ts
			hasLogic = true
		}

		// Tests
		if strings.HasSuffix(fName, "_test.go") || strings.HasSuffix(fName, ".spec.ts") || strings.HasSuffix(fName, ".test.js") {
			hasTest = true
		}

		// Docs
		if ext == ".md" {
			hasDoc = true
		}

		// Assets
		if ext == ".png" || ext == ".svg" || ext == ".jpg" || ext == ".css" {
			hasAsset = true
		}
	}

	// Priority: Entry > Config > Logic > Tests > Assets > Docs
	if hasMain {
		return RoleEntry
	}
	if hasConfig {
		return RoleConfig
	}
	if hasLogic {
		return RoleLogic
	}
	if hasTest {
		return RoleTests
	}
	if hasAsset {
		return RoleAssets
	}
	if hasDoc {
		return RoleDocs
	}

	// Fallback to name-based role
	if nameRole != RoleNone {
		return nameRole
	}

	return RoleNone
}
