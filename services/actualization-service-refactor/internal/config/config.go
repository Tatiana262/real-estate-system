package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	App             AppConfig             `mapstructure:"app"`
	HttpServer      HttpServerConfig      `mapstructure:"http_server"`
	Database        DbConfig              `mapstructure:"database"`
	Rabbitmq        RabbitmqConfig        `mapstructure:"rabbitmq"`
	StorageSvc      StorageSvcConfig      `mapstructure:"storage_service"`
	TaskSvc         TaskSvcConfig		`mapstructure:"task_service"`
	StdLogger       StdLoggerConfig       `mapstructure:"logger"`
}

type AppConfig struct {
	Name string `mapstructure:"name"`
}

type HttpServerConfig struct {
	Port string `mapstructure:"port"`
}

type DbConfig struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Name     string `mapstructure:"name"`
	SSLMode  string `mapstructure:"sslmode"`
}

func (c *DbConfig) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.User, c.Password, c.Host, c.Port, c.Name, c.SSLMode)
}

type RabbitmqConfig struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
}

func (c *RabbitmqConfig) DSN() string {
	return fmt.Sprintf("amqp://%s:%s@%s:%s/",
		c.User, c.Password, c.Host, c.Port)
}

type StorageSvcConfig struct {
	Host string `mapstructure:"host"`
	Port string `mapstructure:"port"`
}

func (c *StorageSvcConfig) DSN() string {
	return fmt.Sprintf("%s:%s",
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
