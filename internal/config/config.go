package config

import (
	"strings"

	"github.com/spf13/viper"

	"com.hihonor.imageagent/pkgs/kafka"
	"com.hihonor.imageagent/pkgs/log"
	"com.hihonor.imageagent/pkgs/redis"
	"com.hihonor.imageagent/pkgs/riskcontrol"
)

var globalConfig *Config

// Config 应用配置
type Config struct {
	Server      ServerConfig       `mapstructure:"server"`
	Triton      TritonConfig       `mapstructure:"triton"`
	Doubao      LLMConfig          `mapstructure:"doubao"`
	Qianwen     LLMConfig          `mapstructure:"qianwen"`
	LLM         LLMSelect          `mapstructure:"llm"`
	Redis       *redis.Config      `mapstructure:"redis"`
	Kafka       *kafka.Config      `mapstructure:"kafka"`
	RiskControl riskcontrol.Config `mapstructure:"risk_control"`
	Auth        AuthConfig         `mapstructure:"auth"`
	Log         log.Config         `mapstructure:"log"`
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
	APIKey  string   `mapstructure:"api_key"`
	Host    string   `mapstructure:"host"`
	Model   string   `mapstructure:"model"`
	Headers []string `mapstructure:"headers"`
}

type AuthConfig struct {
	JwtSecret   string   `mapstructure:"jwt_secret"`
	UAWhiteList []string `mapstructure:"ua_white_list"`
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

// 加载配置
func init() {
	v := viper.New()

	v.SetConfigFile("agent.yaml")
	v.SetConfigType("yaml")

	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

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
		log.Fatalf("failed to read config file: %v", err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		log.Fatalf("failed to parse config file: %v", err)
	}

	globalConfig = &cfg
}

func Get() *Config {
	return globalConfig
}
