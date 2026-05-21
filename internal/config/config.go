package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Config 应用配置
type Config struct {
	Server ServerConfig `yaml:"server"`
	Triton TritonConfig `yaml:"triton"`
	Doubao LLMConfig   `yaml:"doubao"`
	Qianwen LLMConfig  `yaml:"qianwen"`
	LLM    LLMSelect   `yaml:"llm"`
}

// ServerConfig 服务配置
type ServerConfig struct {
	Port int `yaml:"port"`
}

// TritonConfig Triton配置
type TritonConfig struct {
	URL string `yaml:"url"`
}

// LLMConfig 大模型配置
type LLMConfig struct {
	APIKey string `yaml:"api_key"`
	URL    string `yaml:"url"`
	Model  string `yaml:"model"`
}

// LLMSelect 大模型选择配置
type LLMSelect struct {
	Provider string `yaml:"provider"`
}

// GetActiveLLM 根据provider配置返回当前使用的大模型配置
func (c *Config) GetActiveLLM() *LLMConfig {
	switch c.LLM.Provider {
	case "qianwen":
		return &c.Qianwen
	default:
		return &c.Doubao
	}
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
