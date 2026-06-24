package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	App              AppConfig              `mapstructure:"app"`
	HttpServer       HttpServerConfig       `mapstructure:"http_server"`
	AuthSvc          AuthSvcConfig          `mapstructure:"auth_service"`
	StorageSvc       StorageSvcConfig       `mapstructure:"storage_service"`
	FavoritesSvc     FavoritesSvcConfig     `mapstructure:"favorites_service"`
	ActualizationSvc ActualizationSvcConfig `mapstructure:"actualization_service"`
	TaskSvc          TaskSvcConfig          `mapstructure:"task_service"`
	StdLogger        StdLoggerConfig        `mapstructure:"logger"`
}

type AppConfig struct {
	Name string `mapstructure:"name"`
}

type HttpServerConfig struct {
	Port string `mapstructure:"port"`
}

type AuthSvcConfig struct {
	Host string `mapstructure:"host"`
	Port string `mapstructure:"port"`
}

func (c *AuthSvcConfig) DSN() string {
	return fmt.Sprintf("http://%s:%s",
		c.Host, c.Port)
}

type StorageSvcConfig struct {
	Host string `mapstructure:"host"`
	Port string `mapstructure:"port"`
}

func (c *StorageSvcConfig) DSN() string {
	return fmt.Sprintf("http://%s:%s",
		c.Host, c.Port)
}

type FavoritesSvcConfig struct {
	Host string `mapstructure:"host"`
	Port string `mapstructure:"port"`
}

func (c *FavoritesSvcConfig) DSN() string {
	return fmt.Sprintf("http://%s:%s",
		c.Host, c.Port)
}

type ActualizationSvcConfig struct {
	Host string `mapstructure:"host"`
	Port string `mapstructure:"port"`
}

func (c *ActualizationSvcConfig) DSN() string {
	return fmt.Sprintf("http://%s:%s",
		c.Host, c.Port)
}

type TaskSvcConfig struct {
	Host string `mapstructure:"host"`
	Port string `mapstructure:"port"`
}

func (c *TaskSvcConfig) DSN() string {
	return fmt.Sprintf("http://%s:%s",
		c.Host, c.Port)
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
