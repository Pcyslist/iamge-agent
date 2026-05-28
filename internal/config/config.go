package config

import (
	"os"
	"strings"

	"github.com/spf13/viper"
)

// Config 应用配置
type Config struct {
	Server  ServerConfig `mapstructure:"server"`
	Triton  TritonConfig `mapstructure:"triton"`
	Doubao  LLMConfig    `mapstructure:"doubao"`
	Qianwen LLMConfig    `mapstructure:"qianwen"`
	LLM     LLMSelect    `mapstructure:"llm"`
}

// ServerConfig 服务配置
type ServerConfig struct {
	Port int `mapstructure:"port"`
}

// TritonConfig Triton配置
type TritonConfig struct {
	Host string `mapstructure:"host"`
}

// LLMConfig 大模型配置
type LLMConfig struct {
	APIKey string `mapstructure:"api_key"`
	Host   string `mapstructure:"host"`
	Model  string `mapstructure:"model"`
}

// LLMSelect 大模型选择配置
type LLMSelect struct {
	Provider string `mapstructure:"provider"`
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
//
// 优先级：环境变量 > 配置文件。
// 配置文件路径默认为 CWD 下的 agent.yaml，可通过 CONFIG_PATH 覆盖。
// 环境变量使用大写下划线形式映射 yaml 路径，例如：
//
//	SERVER_PORT=9090
//	LLM_PROVIDER=qianwen
//	TRITON_URL=http://...
//	DOUBAO_API_KEY=xxx
//	DOUBAO_MODEL=ep-xxx
//	QIANWEN_API_KEY=xxx
func Load() *Config {
	v := viper.New()

	v.SetConfigType("yaml")
	v.SetConfigFile(getEnv("CONFIG_PATH", "agent.yaml"))

	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	// 显式绑定每个 key，确保即使 yaml 中没有该字段，环境变量也能生效
	for _, key := range []string{
		"server.port",
		"triton.url",
		"doubao.api_key", "doubao.url", "doubao.model",
		"qianwen.api_key", "qianwen.url", "qianwen.model",
		"llm.provider",
	} {
		_ = v.BindEnv(key)
	}

	if err := v.ReadInConfig(); err != nil {
		panic("failed to read config file: " + err.Error())
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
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
