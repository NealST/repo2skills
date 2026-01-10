package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/NealST/repo2skills/generate/model"

	"github.com/spf13/viper"
)

const (
	ConfigFileName = ".r2s"
	ConfigFileType = "yaml"
)

type AppConfig struct {
	LLM                  model.LLMConfig `mapstructure:"llm" yaml:"llm"`
	InternalPackageScope string          `mapstructure:"internal_package_scope" yaml:"internal_package_scope"`
}

// InitConfig initializes viper settings
func InitConfig() {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	viper.AddConfigPath(home)
	viper.AddConfigPath(".")
	viper.SetConfigName(ConfigFileName)
	viper.SetConfigType(ConfigFileType)
}

// Exists checks if the config file exists
func Exists() bool {
	InitConfig()
	return viper.ReadInConfig() == nil
}

// LoadConfig loads the configuration from file
func LoadConfig() (*AppConfig, error) {
	InitConfig()

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var config AppConfig
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	return &config, nil
}

// SaveConfig saves the configuration to file
func SaveConfig(config *AppConfig) error {
	viper.Set("llm", config.LLM)

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	configPath := filepath.Join(home, fmt.Sprintf("%s.%s", ConfigFileName, ConfigFileType))
	return viper.WriteConfigAs(configPath)
}
