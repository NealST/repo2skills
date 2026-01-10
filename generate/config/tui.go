package config

import (
	"fmt"
	"os"
	"github.com/NealST/repo2skills/generate/model"

	"github.com/charmbracelet/huh"
)

// RunSetupWizard runs the interactive configuration wizard
func RunSetupWizard() (*AppConfig, error) {
	var (
		enabled       bool
		provider      string
		modelName     string // Avoid shadowing package name
		baseURL       string
		apiKey        string
		internalScope string
		useDetected   bool
	)

	// Defaults
	enabled = false
	provider = "ollama"
	modelName = "llama3"
	baseURL = "http://localhost:11434"
	internalScope = ""

	// Auto-detect scope
	cwd, _ := os.Getwd()
	detectedScope, found := detectInternalScope(cwd)

	// Form definition
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title("Enable LLM Semantic Summaries?").
				Description("Use AI to generate descriptions for your code.").
				Value(&enabled),
		),

		// Provider Selection (Only if enabled)
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Select LLM Provider").
				Options(
					huh.NewOption("Ollama (Local)", "ollama"),
					huh.NewOption("OpenAI (Cloud)", "openai"),
				).
				Value(&provider),
		).WithHideFunc(func() bool {
			return !enabled
		}),

		// Model & Endpoint
		huh.NewGroup(
			huh.NewInput().
				Title("Model Name").
				Description("e.g., llama3, gpt-4o").
				Value(&modelName),

			huh.NewInput().
				Title("Base URL").
				Description("Default: http://localhost:11434 for Ollama").
				Value(&baseURL),
		).WithHideFunc(func() bool {
			return !enabled
		}),

		// API Key (Only for OpenAI)
		huh.NewGroup(
			huh.NewInput().
				Title("API Key").
				Description("Required for cloud providers").
				EchoMode(huh.EchoModePassword).
				Value(&apiKey),
		).WithHideFunc(func() bool {
			return !enabled || provider == "ollama"
		}),

		// Internal Package Scope Detection
		huh.NewGroup(
			huh.NewConfirm().
				Title(fmt.Sprintf("Detected internal scope '%s'. Use it?", detectedScope)).
				Description("Found in package.json dependencies.").
				Value(&useDetected),
		).WithHideFunc(func() bool {
			return !found
		}),

		// Internal Package Scope Input (If not detected or rejected)
		huh.NewGroup(
			huh.NewInput().
				Title("Internal Package Scope").
				Description("e.g., @ali, @google").
				Value(&internalScope),
		).WithHideFunc(func() bool {
			return found && useDetected
		}),
	)

	err := form.Run()
	if err != nil {
		return nil, err
	}

	if found && useDetected {
		internalScope = detectedScope
	}

	if !enabled {
		return &AppConfig{
			LLM:                  model.LLMConfig{Enabled: false},
			InternalPackageScope: internalScope,
		}, nil
	}

	return &AppConfig{
		LLM: model.LLMConfig{
			Enabled:  enabled,
			Provider: provider,
			Model:    modelName,
			BaseURL:  baseURL,
			APIKey:   apiKey,
		},
		InternalPackageScope: internalScope,
	}, nil
}
