package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	trigger_pipeline "release-manager/trigger-pipeline"
)

func SaveConfig(creds trigger_pipeline.BitbucketCreds) error {
	home, _ := os.UserHomeDir()
	configPath := filepath.Join(home, ".wails-release-tool.json")

	data, _ := json.MarshalIndent(creds, "", "  ")
	return os.WriteFile(configPath, data, 0644)
}

func LoadConfig() trigger_pipeline.BitbucketCreds {
	home, _ := os.UserHomeDir()
	configPath := filepath.Join(home, ".wails-release-tool.json")

	var creds trigger_pipeline.BitbucketCreds
	data, err := os.ReadFile(configPath)
	if err == nil {
		json.Unmarshal(data, &creds)
	}
	return creds
}
