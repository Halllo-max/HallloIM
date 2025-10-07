package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

// LoadConfig 从 YAML 文件加载完整配置
func LoadConfig(configFile string) (*Config, error) {
	data, err := os.ReadFile(configFile)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

// LoadBaseConfig 加载基础配置（仅数据库、Redis 等）
func LoadBaseConfig(configFile string) (*BaseConfig, error) {
	data, err := os.ReadFile(configFile)
	if err != nil {
		return nil, err
	}

	var config struct {
		BaseConfig `yaml:",inline"`
	}

	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config.BaseConfig, nil
}
