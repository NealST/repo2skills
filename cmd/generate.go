/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"
	"github.com/NealST/repo2skills/generate"
	"github.com/NealST/repo2skills/generate/config"

	"github.com/spf13/cobra"
)

// generateCmd represents the generate command
var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate skills for your repository",
	Long:  `Generate is a command that helps you create skills for your repository quickly and efficiently.`,
	Run: func(cmd *cobra.Command, args []string) {
		cwd, err := os.Getwd()
		if err != nil {
			fmt.Println("Error getting current working directory:", err)
			return
		}
		// 1. Check Config Existence & Interactive Setup
		if !config.Exists() {
			isCI := os.Getenv("CI") == "true" || os.Getenv("GITHUB_ACTIONS") == "true"
			if !isCI {
				fmt.Println("🛠️ No configuration found. Starting setup wizard...")
				newConfig, err := config.RunSetupWizard()
				if err != nil {
					fmt.Printf("❌ Setup failed: %v\n", err)
					return
				}
				if err := config.SaveConfig(newConfig); err != nil {
					fmt.Printf("⚠️ Failed to save config: %v\n", err)
				} else {
					fmt.Println("✅ Configuration saved to ~/.r2s.yaml")
				}
			}
		}

		// 2. Load Config
		appConfig, err := config.LoadConfig()
		if err != nil {
			// If load fails (or doesn't exist and skipped setup), use defaults
			appConfig = &config.AppConfig{}
		}

		// 3. Merge CLI Flags (Flags override config)
		llmEnabled, _ := cmd.Flags().GetBool("llm")
		if cmd.Flags().Changed("llm") {
			appConfig.LLM.Enabled = llmEnabled
		}

		llmProvider, _ := cmd.Flags().GetString("llm-provider")
		if cmd.Flags().Changed("llm-provider") {
			appConfig.LLM.Provider = llmProvider
		}

		llmModel, _ := cmd.Flags().GetString("llm-model")
		if cmd.Flags().Changed("llm-model") {
			appConfig.LLM.Model = llmModel
		}

		llmBaseURL, _ := cmd.Flags().GetString("llm-base-url")
		if cmd.Flags().Changed("llm-base-url") {
			appConfig.LLM.BaseURL = llmBaseURL
		}

		llmKey, _ := cmd.Flags().GetString("llm-key")
		if cmd.Flags().Changed("llm-key") {
			appConfig.LLM.APIKey = llmKey
		}

		internalScope, _ := cmd.Flags().GetString("internal-package-scope")
		if cmd.Flags().Changed("internal-package-scope") {
			appConfig.InternalPackageScope = internalScope
		}

		force, _ := cmd.Flags().GetBool("force")
		generate.GenerateSourceCodeSkills(cwd, appConfig, force)
	},
}

func init() {
	rootCmd.AddCommand(generateCmd)

	generateCmd.Flags().BoolP("force", "f", false, "Force full regeneration of skills")

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// generateCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// generateCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
