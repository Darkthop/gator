package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DBURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func getConfigFilePath() (string, error) {
	HomeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get user home directory: %w", err)
	}
	return filepath.Join(HomeDir, configFileName), nil
}

func Read() (Config, error) {
	configFilePath, err := getConfigFilePath()
	var cfg Config
	if err != nil {
		return cfg, fmt.Errorf("failed to get config file path: %w", err)
	}
	fileData, err := os.ReadFile(configFilePath)
	if err != nil {
		return cfg, fmt.Errorf("failed to read file: %w", err)
	}
	err = json.Unmarshal(fileData, &cfg)
	if err != nil {
		return cfg, fmt.Errorf("failed to Unmarshal data into json: %w", err)
	}

	return cfg, nil
}

func (c *Config) SetUser(user_name string) error {
	c.CurrentUserName = user_name

	return write(*c)
}

func write(cfg Config) error {
	configFilePath, err := getConfigFilePath()
	if err != nil {
		return fmt.Errorf("failed to get config file path: %w", err)
	}
	data, err := json.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to Marshal config json into bytes: %w", err)
	}
	err = os.WriteFile(configFilePath, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write to file: %w", err)
	}
	return nil
}
