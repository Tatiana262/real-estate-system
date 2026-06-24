package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	App        AppConfig        `mapstructure:"app"`
	GrpcServer GrpcServerConfig `mapstructure:"grpc_server"`
	ProxyPool  ProxyPoolConfig  `mapstructure:"proxy_pool"`
	StdLogger  StdLoggerConfig  `mapstructure:"logger"`
}

type AppConfig struct {
	Name            string        `mapstructure:"name"`
	ShutdownTimeout time.Duration `mapstructure:"shutdown_timeout"`
}

type GrpcServerConfig struct {
	Port string `mapstructure:"port"`
}

type ProxyPoolConfig struct {
	Proxies    []string      `mapstructure:"proxies"`
	BanTimeout time.Duration `mapstructure:"timeout"`
	Delay      time.Duration `mapstructure:"delay"`
}

type StdLoggerConfig struct {
	Level    string `mapstructure:"level"`
	IsJson   bool   `mapstructure:"is_json"`
	UseColor bool   `mapstructure:"use_color"`
}

func LoadConfig(path string) (*Config, error) {
	viper.AddConfigPath(path)
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")

	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &cfg, nil
}
