/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"github.com/NealST/repo2skills/generate/config"

	"github.com/spf13/cobra"
)

// 待实现的配置，
// 单文件模式 or 主索引文件 + 子模块文件模式
// 主语言，英文 or 中文
// 模型服务，云端 provider or 本地 ollama 接入

// configCmd represents the config command
var configCmd = &cobra.Command{
	Use:   "config",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("🛠️ Starting configuration wizard...")
		newConfig, err := config.RunSetupWizard()
		if err != nil {
			fmt.Printf("❌ Configuration failed: %v\n", err)
			return
		}

		if err := config.SaveConfig(newConfig); err != nil {
			fmt.Printf("⚠️ Failed to save config: %v\n", err)
		} else {
			fmt.Println("✅ Configuration saved to ~/.r2s.yaml")
		}
	},
}

func init() {
	rootCmd.AddCommand(configCmd)

	// Global flags for LLM configuration
	rootCmd.PersistentFlags().Bool("llm", false, "Enable LLM for semantic summarization")
	rootCmd.PersistentFlags().String("llm-provider", "ollama", "LLM provider (ollama, openai)")
	rootCmd.PersistentFlags().String("llm-model", "llama3", "LLM model name")
	rootCmd.PersistentFlags().String("llm-base-url", "http://localhost:11434", "LLM Base URL")
	rootCmd.PersistentFlags().String("llm-key", "", "LLM API key (for cloud providers)")
	rootCmd.PersistentFlags().String("internal-package-scope", "", "Internal package scope (e.g., @ali)")
}
