package ts_config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"github.com/NealST/repo2skills/generate/model"
	"time"

	"github.com/tidwall/gjson"
	"gopkg.in/yaml.v3"
)

type TSconfigDoc struct {
	Metadata      model.MarkdownMetaInfo
	ConfigContent string
}

func readTSConfig(repoPath string) (map[string]interface{}, error) {
	tsconfigPath := filepath.Join(repoPath, "tsconfig.json")
	if _, err := os.Stat(tsconfigPath); os.IsNotExist(err) {
		return nil, nil
	}
	content, err := os.ReadFile(tsconfigPath)
	if err != nil {
		return nil, err
	}

	if !gjson.ValidBytes(content) {
		return nil, fmt.Errorf("invalid json in tsconfig.json")
	}

	result := gjson.ParseBytes(content)
	if result.Value() == nil {
		return nil, nil
	}

	if m, ok := result.Value().(map[string]interface{}); ok {
		return m, nil
	}
	return nil, fmt.Errorf("tsconfig.json is not an object")
}

func getCompilerOptionsDefaults(schema gjson.Result) map[string]interface{} {
	defaults := make(map[string]interface{})

	// definitions.compilerOptionsDefinition.properties.compilerOptions.properties
	properties := schema.Get("definitions.compilerOptionsDefinition.properties.compilerOptions.properties")

	properties.ForEach(func(key, value gjson.Result) bool {
		if defVal := value.Get("default"); defVal.Exists() {
			defaults[key.String()] = defVal.Value()
		}
		return true
	})

	return defaults
}

func removeDefaults(config, defaults map[string]interface{}) {
	for key, val := range config {
		if defaultVal, ok := defaults[key]; ok {
			if val == defaultVal {
				delete(config, key)
			}
		}
	}
}

func fetchTSConfigSchema() (gjson.Result, error) {
	schemaURL := "https://json.schemastore.org/tsconfig.json"

	resp, err := http.Get(schemaURL)
	if err != nil {
		return gjson.Result{}, fmt.Errorf("failed to fetch tsconfig schema: %v", err)
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return gjson.Result{}, fmt.Errorf("failed to read tsconfig schema response body: %v", err)
	}

	if !gjson.ValidBytes(body) {
		return gjson.Result{}, fmt.Errorf("invalid schema json")
	}

	return gjson.ParseBytes(body), nil
}

func GenerateTSConfigSkill(repoPath string) error {
	// 读取项目的 tsconfig.json 文件
	config, err := readTSConfig(repoPath)
	if err != nil {
		return fmt.Errorf("failed to read tsconfig.json: %v", err)
	}
	if config == nil {
		return nil
	}

	// 获取 typescript 官方配置 schema
	schema, err := fetchTSConfigSchema()
	if err != nil {
		return fmt.Errorf("failed to fetch tsconfig schema: %v", err)
	}

	// 提取默认值
	defaults := getCompilerOptionsDefaults(schema)

	// 过滤默认值
	if compilerOptionsRaw, ok := config["compilerOptions"]; ok {
		if compilerOptions, ok := compilerOptionsRaw.(map[string]interface{}); ok {
			removeDefaults(compilerOptions, defaults)
			// 如果 compilerOptions 为空，可以考虑移除它，或者保留为空对象
			if len(compilerOptions) == 0 {
				delete(config, "compilerOptions")
			}
		}
	}

	// 格式化输出
	formattedConfig, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal filtered config: %v", err)
	}

	doc := TSconfigDoc{
		Metadata: model.MarkdownMetaInfo{
			Name:        "tsconfig.json",
			Description: "TypeScript configuration file",
			UpdatedAt:   time.Now(),
		},
		ConfigContent: string(formattedConfig),
	}

	// Generate markdown
	var buf bytes.Buffer

	// Generate yaml front matter
	yamlBytes, err := yaml.Marshal(&doc.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal yaml metadata: %v", err)
	}

	buf.WriteString("---\n")
	buf.Write(yamlBytes)
	buf.WriteString("---\n\n")

	buf.WriteString("# TypeScript Custom Configuration\n\n")
	buf.WriteString("```json\n")
	buf.WriteString(doc.ConfigContent)
	buf.WriteString("\n```\n")

	markdownFilePath := filepath.Join(repoPath, "reposkills/configuration/tsconfig.json.md")

	// Create directory (if not exists)
	err = os.MkdirAll(filepath.Dir(markdownFilePath), os.ModePerm)
	if err != nil {
		return fmt.Errorf("failed to create directory for markdown file: %v", err)
	}

	// Write markdown file
	err = os.WriteFile(markdownFilePath, buf.Bytes(), 0644)
	if err != nil {
		return fmt.Errorf("failed to write markdown file: %v", err)
	}

	fmt.Printf("Generated tsconfig.json skills at: %s\n", markdownFilePath)
	return nil
}
