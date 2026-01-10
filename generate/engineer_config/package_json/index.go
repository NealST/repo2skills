// package.json skills 生成

package package_json

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/tidwall/gjson"
	"gopkg.in/yaml.v3"

	"github.com/NealST/repo2skills/generate/model"
)

type PackageJsonDoc struct {
	Metadata model.MarkdownMetaInfo
	// ...
}

func getPackageJsonInfo(repoPath string) (gjson.Result, error) {
	packageJsonPath := filepath.Join(repoPath, "package.json")

	if _, err := os.Stat(packageJsonPath); os.IsNotExist(err) {
		return gjson.Result{}, fmt.Errorf("package.json not found in %s", repoPath)
	}

	// 读取并解析 package.json 文件
	content, err := os.ReadFile(packageJsonPath)
	if err != nil {
		return gjson.Result{}, fmt.Errorf("failed to read package.json: %v", err)
	}

	if !gjson.ValidBytes(content) {
		return gjson.Result{}, fmt.Errorf("invalid json in package.json")
	}

	return gjson.ParseBytes(content), nil
}

func writeDependencyItemSkill(repoPath string, depName string, internalScope string) {
	fmt.Printf("generating skills for **%s**\n", depName)
	depDirPath := filepath.Join(repoPath, "node_modules", depName)
	if _, err := os.Stat(depDirPath); os.IsNotExist(err) {
		fmt.Printf("dependency %s not found in node_modules\n", depName)
		return
	}
	depPkgJson, err := getPackageJsonInfo(depDirPath)
	if err != nil {
		fmt.Printf("failed to get package.json for dependency %s: %v\n", depName, err)
		return
	}
	var buf bytes.Buffer
	now := time.Now()
	meta := model.MarkdownMetaInfo{
		Name:        strings.ReplaceAll(depPkgJson.Get("name").String(), " ", "-"),
		Description: depPkgJson.Get("description").String(),
		UpdatedAt:   now,
	}

	// 生成 yaml front matter 部分
	yamlBytes, err := yaml.Marshal(&meta)
	if err != nil {
		fmt.Println("failed to marshal yaml metadata:", err)
		return
	}

	buf.WriteString("---\n")
	buf.Write(yamlBytes)
	buf.WriteString("---\n\n")

	// Special handling for internal packages
	if aliContent, isAli := processInternalDependency(repoPath, depName, internalScope); isAli {
		buf.WriteString("\n\n## 导出定义 (Exported Definitions)\n\n")
		buf.WriteString(aliContent)
	}

	// Add guidance for more details
	buf.WriteString("\n\n### 📚 Need more details?\n")
	buf.WriteString("If the type definitions above are not enough (e.g., you need to understand specific error codes or configuration options), use the tool:\n")
	buf.WriteString(fmt.Sprintf("`read_file(\"node_modules/%s/README.md\")`\n", depName))
	buf.WriteString(fmt.Sprintf("or inspect the source code in `node_modules/%s/src/` if available.\n", depName))

	dependencyMarkdownFilePath := filepath.Join(repoPath, "reposkills/configuration/dependencies", fmt.Sprintf("%s.md", strings.ReplaceAll(depName, "/", "_")))
	// 创建目录（如果不存在）
	err = os.MkdirAll(filepath.Dir(dependencyMarkdownFilePath), os.ModePerm)
	if err != nil {
		fmt.Println("failed to create directory for dependency markdown file:", err)
		return
	}

	// 写入 markdown 文件
	err = os.WriteFile(dependencyMarkdownFilePath, buf.Bytes(), 0644)
	if err != nil {
		fmt.Println("failed to write dependency markdown file:", err)
		return
	}
	fmt.Printf("Generated dependency %s skill at: %s\n", depName, dependencyMarkdownFilePath)
}

func writeDependency(buf *bytes.Buffer, title string, deps gjson.Result, repoPath string, internalScope string) {
	if deps.Exists() && len(deps.Map()) > 0 {
		buf.WriteString(fmt.Sprintf("### %s\n\n", title))

		depsMap := deps.Map()
		keys := make([]string, 0, len(depsMap))
		for k := range depsMap {
			keys = append(keys, k)
		}

		sort.Strings(keys)

		for _, depName := range keys {
			version := depsMap[depName].String()
			lockedVersion := getLockedVersion(repoPath, depName)

			versionDisplay := fmt.Sprintf("`%s`", version)
			if lockedVersion != "" {
				versionDisplay = fmt.Sprintf("`%s` (installed: `%s`)", version, lockedVersion)
			}

			if isInternalPackage(depName, internalScope) {
				writeDependencyItemSkill(repoPath, depName, internalScope)
				buf.WriteString(fmt.Sprintf("- **%s**: %s, 依赖包使用详情可见: `./dependencies/%s.md` \n", depName, versionDisplay, strings.ReplaceAll(depName, "/", "_")))
			} else {
				buf.WriteString(fmt.Sprintf("- **%s**: %s\n", depName, versionDisplay))
			}
		}

		buf.WriteString("\n")
	}
}

func generatePackageJsonMarkdown(pkg gjson.Result, repoPath string, internalScope string) string {
	var buf bytes.Buffer

	if err := generateMetadata(&buf, pkg); err != nil {
		return ""
	}

	generateOverview(&buf, pkg)
	generateDependenciesSection(&buf, pkg, repoPath, internalScope)
	generateScripts(&buf, pkg)
	generateWorkspaces(&buf, pkg, repoPath)
	generateEngines(&buf, pkg)
	generateMainEntry(&buf, pkg)

	return buf.String()
}

func generateMetadata(buf *bytes.Buffer, pkg gjson.Result) error {
	now := time.Now()
	name := pkg.Get("name").String()

	meta := model.MarkdownMetaInfo{
		Name:        fmt.Sprintf("package-json-info-%s", strings.ReplaceAll(name, " ", "-")),
		Description: fmt.Sprintf("前端项目 `%s` 的 package.json 结构化知识描述。包含其依赖、脚本和环境要求。", name),
		UpdatedAt:   now,
	}

	yamlBytes, err := yaml.Marshal(&meta)
	if err != nil {
		fmt.Println("failed to marshal yaml metadata:", err)
		return err
	}

	buf.WriteString("---\n")
	buf.Write(yamlBytes)
	buf.WriteString("---\n\n")
	return nil
}

func generateOverview(buf *bytes.Buffer, pkg gjson.Result) {
	name := pkg.Get("name").String()
	desc := pkg.Get("description").String()
	version := pkg.Get("version").String()

	buf.WriteString(fmt.Sprintf("# 项目概览： %s\n\n", name))
	if desc != "" {
		buf.WriteString(fmt.Sprintf("## 描述\n\n%s\n\n", desc))
	}
	buf.WriteString(fmt.Sprintf("## 版本\n\n%s\n\n", version))
}

func generateDependenciesSection(buf *bytes.Buffer, pkg gjson.Result, repoPath string, internalScope string) {
	buf.WriteString("## 依赖管理\n\n")
	writeDependency(buf, "生产依赖 (dependencies)", pkg.Get("dependencies"), repoPath, internalScope)
	writeDependency(buf, "开发依赖 (devDependencies)", pkg.Get("devDependencies"), repoPath, internalScope)
	writeDependency(buf, "对等依赖 (peerDependencies)", pkg.Get("peerDependencies"), repoPath, internalScope)
	writeDependency(buf, "可选依赖 (optionalDependencies)", pkg.Get("optionalDependencies"), repoPath, internalScope)
}

func generateScripts(buf *bytes.Buffer, pkg gjson.Result) {
	scripts := pkg.Get("scripts").Map()
	if len(scripts) > 0 {
		buf.WriteString("## 项目脚本\n\n")
		buf.WriteString("可以通过 `npm run <script-name>` 来执行以下脚本：\n\n")

		keys := make([]string, 0, len(scripts))
		for k := range scripts {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		for _, scriptName := range keys {
			command := scripts[scriptName].String()
			buf.WriteString(fmt.Sprintf("- `%s`: `%s`\n", scriptName, command))
		}

		buf.WriteString("\n")
	}
}

func generateWorkspaces(buf *bytes.Buffer, pkg gjson.Result, repoPath string) {
	workspaces := pkg.Get("workspaces")
	var workspacePatterns []string

	if workspaces.IsArray() {
		for _, r := range workspaces.Array() {
			workspacePatterns = append(workspacePatterns, r.String())
		}
	} else if workspaces.IsObject() {
		// Support {"packages": ["..."]} format
		if packages := workspaces.Get("packages"); packages.IsArray() {
			for _, r := range packages.Array() {
				workspacePatterns = append(workspacePatterns, r.String())
			}
		}
	}

	if len(workspacePatterns) > 0 {
		buf.WriteString("## Workspaces\n\n")
		buf.WriteString("This project manages multiple packages (monorepo):\n\n")

		var workspaceDirs []string
		for _, pattern := range workspacePatterns {
			// Resolve glob pattern relative to repoPath
			matches, err := filepath.Glob(filepath.Join(repoPath, pattern))
			if err != nil {
				fmt.Printf("failed to glob workspace pattern %s: %v\n", pattern, err)
				continue
			}
			workspaceDirs = append(workspaceDirs, matches...)
		}

		// Sort for consistent output
		sort.Strings(workspaceDirs)

		for _, wsDir := range workspaceDirs {
			wsPkgPath := filepath.Join(wsDir, "package.json")
			if _, err := os.Stat(wsPkgPath); err == nil {
				// Read workspace package.json
				if wsPkgContent, err := os.ReadFile(wsPkgPath); err == nil {
					wsPkg := gjson.ParseBytes(wsPkgContent)
					wsName := wsPkg.Get("name").String()
					wsVersion := wsPkg.Get("version").String()
					wsDesc := wsPkg.Get("description").String()
					wsPrivate := wsPkg.Get("private").Bool()

					relPath, _ := filepath.Rel(repoPath, wsDir)

					// Format: - **name** (`version`) - description [private]
					// Link to directory?

					line := fmt.Sprintf("- **%s**", wsName)
					if wsVersion != "" {
						line += fmt.Sprintf(" (`%s`)", wsVersion)
					}
					if wsPrivate {
						line += " 🔒"
					}
					line += fmt.Sprintf(": `%s`", relPath)
					if wsDesc != "" {
						line += fmt.Sprintf(" - %s", wsDesc)
					}
					buf.WriteString(line + "\n")
				}
			}
		}
		buf.WriteString("\n")
	}
}

func generateEngines(buf *bytes.Buffer, pkg gjson.Result) {
	engines := pkg.Get("engines").Map()
	if len(engines) > 0 {
		buf.WriteString("## 运行环境要求\n\n")
		keys := make([]string, 0, len(engines))
		for k := range engines {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		for _, engine := range keys {
			version := engines[engine].String()
			buf.WriteString(fmt.Sprintf("- **%s**: `%s`\n", engine, version))
		}

		buf.WriteString("\n")
	}
}

func generateMainEntry(buf *bytes.Buffer, pkg gjson.Result) {
	main := pkg.Get("main").String()
	if main != "" {
		buf.WriteString(fmt.Sprintf("## 入口文件\n\n`%s`\n\n", main))
	}
}

func GeneratePackageJsonSkills(repoPath string, internalScope string) {
	pkgJson, err := getPackageJsonInfo(repoPath)
	if err != nil {
		fmt.Println("parse dependency Error:", err)
		return
	}
	markdownContent := generatePackageJsonMarkdown(pkgJson, repoPath, internalScope)
	markdownFilePath := filepath.Join(repoPath, "reposkills/configuration/package.json.md")

	// 创建目录（如果不存在）
	err = os.MkdirAll(filepath.Dir(markdownFilePath), os.ModePerm)
	if err != nil {
		fmt.Println("failed to create directory for markdown file:", err)
		return
	}

	// 写入 markdown 文件
	err = os.WriteFile(markdownFilePath, []byte(markdownContent), 0644)
	if err != nil {
		fmt.Println("failed to write markdown file:", err)
		return
	}
	fmt.Println("Generated package.json skills at:", markdownFilePath)
}
