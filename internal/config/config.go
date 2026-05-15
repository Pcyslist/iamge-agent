package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Config 应用配置
type Config struct {
	Server ServerConfig `yaml:"server"`
	Triton TritonConfig `yaml:"triton"`
	Doubao DoubaoConfig `yaml:"doubao"`
}

// ServerConfig 服务配置
type ServerConfig struct {
	Port int `yaml:"port"`
}

// TritonConfig Triton配置
type TritonConfig struct {
	URL string `yaml:"url"`
}

// DoubaoConfig Doubao配置
type DoubaoConfig struct {
	APIKey string `yaml:"api_key"`
	URL    string `yaml:"url"`
	Model  string `yaml:"model"`
}

// Load 加载配置
func Load() *Config {
	configPath := getEnv("CONFIG_PATH", "agent.yaml")

	data, err := os.ReadFile(configPath)
	if err != nil {
		panic("failed to read config file: " + err.Error())
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		panic("failed to parse config file: " + err.Error())
	}

	return &cfg
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
