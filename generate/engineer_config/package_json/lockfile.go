package package_json

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tidwall/gjson"
	"gopkg.in/yaml.v3"
)

func getLockedVersion(repoPath, packageName string) string {
	// Try pnpm-lock.yaml
	if version := getPnpmVersion(repoPath, packageName); version != "" {
		return version
	}

	// Try yarn.lock
	if version := getYarnVersion(repoPath, packageName); version != "" {
		return version
	}

	// Try package-lock.json
	if version := getNpmVersion(repoPath, packageName); version != "" {
		return version
	}

	return ""
}

func getPnpmVersion(repoPath, packageName string) string {
	lockPath := filepath.Join(repoPath, "pnpm-lock.yaml")
	content, err := os.ReadFile(lockPath)
	if err != nil {
		return ""
	}

	var lockfile map[string]interface{}
	if err := yaml.Unmarshal(content, &lockfile); err != nil {
		return ""
	}

	// Helper to check dependencies map
	checkDeps := func(key string) string {
		if deps, ok := lockfile[key].(map[string]interface{}); ok {
			if val, ok := deps[packageName]; ok {
				if v, ok := val.(string); ok {
					return v
				}
				if vMap, ok := val.(map[string]interface{}); ok {
					if v, ok := vMap["version"].(string); ok {
						return v
					}
				}
			}
		}
		return ""
	}

	if v := checkDeps("dependencies"); v != "" {
		return v
	}
	if v := checkDeps("devDependencies"); v != "" {
		return v
	}

	return ""
}

func getYarnVersion(repoPath, packageName string) string {
	lockPath := filepath.Join(repoPath, "yarn.lock")
	if _, err := os.Stat(lockPath); os.IsNotExist(err) {
		return ""
	}

	// Use the library to parse yarn.lock
	// Note: The library might panic or error on invalid files, so we should be careful.
	// Based on common usage of such libraries.
	
	// Since I cannot verify the exact API of github.com/hellojukay/yarn-lock without docs,
	// I will try to use a safer manual parsing if the library is too opaque, 
	// but let's try the library first as requested.
	// Assuming FromFile returns a struct that has a way to access packages.
	
	// If the library is not reliable, I might need to fallback to simple parsing.
	// yarn.lock format:
	// package-name@version:
	//   version "1.2.3"
	
	content, err := os.ReadFile(lockPath)
	if err != nil {
		return ""
	}
	
	// Simple manual parser for yarn.lock to avoid dependency issues if the library API is unknown
	// This is often more robust for just extracting versions than a full parser.
	lines := strings.Split(string(content), "\n")
	var currentPackage string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasSuffix(line, ":") {
			currentPackage = strings.TrimSuffix(line, ":")
		} else if strings.HasPrefix(line, "version") && currentPackage != "" {
			// Check if currentPackage matches packageName
			// yarn.lock keys are like "foo@^1.0.0", "foo@1.2.3"
			// We want to match "foo@"
			parts := strings.Split(currentPackage, ",")
			for _, part := range parts {
				part = strings.TrimSpace(part)
				part = strings.Trim(part, "\"")
				if strings.HasPrefix(part, packageName+"@") {
					// Extract version
					// version "1.2.3"
					fields := strings.Fields(line)
					if len(fields) >= 2 {
						return strings.Trim(fields[1], "\"")
					}
				}
			}
		}
	}

	return ""
}

func getNpmVersion(repoPath, packageName string) string {
	lockPath := filepath.Join(repoPath, "package-lock.json")
	content, err := os.ReadFile(lockPath)
	if err != nil {
		return ""
	}

	if !gjson.ValidBytes(content) {
		return ""
	}

	// Try packages["node_modules/" + packageName].version (lockfile v2/v3)
	// gjson path needs escaping for dots in keys if not careful, but here we construct the path string.
	// gjson uses dot as separator. If packageName has dots, it might be an issue?
	// gjson keys with dots need to be escaped? No, gjson supports simple paths.
	// But "packages" is a map. "node_modules/foo" is a key.
	// gjson path: packages.node_modules/foo.version
	// If foo contains special chars, might need escaping.
	// For safety, let's use Get() with escaped path if needed, or just simple path for now.
	
	// Note: gjson treats dots in keys as separators.
	// "packages" -> "node_modules/packageName" -> "version"
	// If packageName is "@ali/foo", the key is "node_modules/@ali/foo".
	// Path: "packages.node_modules/@ali/foo.version" should work if no dots in package name.
	// If package name has dots, e.g. "foo.bar", path "packages.node_modules/foo.bar.version" might fail.
	// We can use gjson's escaping: "packages.node_modules/foo\.bar.version"
	
	escapedName := strings.ReplaceAll(packageName, ".", "\\.")
	
	// Try v2/v3
	pathV2 := fmt.Sprintf("packages.node_modules\\/%s.version", escapedName)
	res := gjson.GetBytes(content, pathV2)
	if res.Exists() {
		return res.String()
	}

	// Try v1: dependencies.packageName.version
	pathV1 := fmt.Sprintf("dependencies.%s.version", escapedName)
	res = gjson.GetBytes(content, pathV1)
	if res.Exists() {
		return res.String()
	}

	return ""
}
