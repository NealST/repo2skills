package model

import "time"

// ProjectContext represents the global "World View" of the project.
type ProjectContext struct {
	RootPath             string            `json:"root_path"`
	Name                 string            `json:"name"`
	Language             string            `json:"language"`       // e.g., "Go", "TypeScript"
	Framework            string            `json:"framework"`      // e.g., "Gin", "Next.js"
	BuildTool            string            `json:"build_tool"`     // e.g., "go build", "pnpm"
	ImportAliases        map[string]string `json:"import_aliases"` // e.g., "@/": "./src/"
	Dependencies         []Dependency      `json:"dependencies"`
	EnvVars              []string          `json:"env_vars"` // From .env.example
	LLM                  LLMConfig         `json:"llm"`
	InternalPackageScope string            `json:"internal_package_scope"`
}

type LLMConfig struct {
	Enabled  bool   `json:"enabled" yaml:"enabled" mapstructure:"enabled"`
	Provider string `json:"provider" yaml:"provider" mapstructure:"provider"` // "ollama" or "openai"
	Model    string `json:"model" yaml:"model" mapstructure:"model"`          // e.g., "llama3", "gpt-4o"
	BaseURL  string `json:"base_url" yaml:"base_url" mapstructure:"base_url"` // e.g., "http://localhost:11434"
	APIKey   string `json:"api_key" yaml:"api_key" mapstructure:"api_key"`    // For cloud providers
}

type Dependency struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Type    string `json:"type"` // "production", "dev", "peer"
}

// Module represents a logical grouping of code (a Spoke).
type Module struct {
	Name         string          `json:"name"`
	Path         string          `json:"path"` // Relative path from root
	Type         string          `json:"type"` // "domain", "infrastructure", "utils", "entry"
	Description  string          `json:"description"`
	Files        []string        `json:"files"`
	Dependencies []string        `json:"dependencies"` // Names of other modules this module depends on
	Symbols      []*SourceSymbol `json:"symbols"`
}

// SourceSymbol represents a code entity (struct, interface, function).
type SourceSymbol struct {
	Name        string `json:"name"`
	Type        string `json:"type"` // "struct", "interface", "function", "class"
	FilePath    string `json:"file_path"`
	LineNumber  int    `json:"line_number"`
	Signature   string `json:"signature"`
	Description string `json:"description"` // AI generated summary
}

type MarkdownMetaInfo struct {
	Name        string    `yaml:"name"`
	Description string    `yaml:"description"`
	UpdatedAt   time.Time `yaml:"updated_at"`
}
