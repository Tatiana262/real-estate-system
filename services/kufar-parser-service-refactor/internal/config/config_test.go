package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	validYAML := `
app:
  name: "test-app"
database:
  host: "localhost"
  port: "5432"
  user: "yaml_user"
  password: "yaml_password"
  name: "yaml_db"
  sslmode: "disable"
`
	
	invalidYAML := `
app:
  name: "test-app
  - invalid_yaml_syntax: [
`

	tests := []struct {
		name        string
		yamlContent string
		envVars     map[string]string 
		wantErr     bool              
		assertFunc  func(t *testing.T, cfg *Config)
	}{
		{
			name:        "Successful loading only from YAML",
			yamlContent: validYAML,
			envVars:     nil,
			wantErr:     false,
			assertFunc: func(t *testing.T, cfg *Config) {
				if cfg.App.Name != "test-app" {
					t.Errorf("expected app name 'test-app', got '%s'", cfg.App.Name)
				}
				if cfg.Database.Password != "yaml_password" {
					t.Errorf("expected yaml password, got '%s'", cfg.Database.Password)
				}
				if cfg.Database.User != "yaml_user" {
					t.Errorf("expected yaml user, got '%s'", cfg.Database.User)
				}
			},
		},
		{
			name:        "Overriding YAML via ENV",
			yamlContent: validYAML,
			envVars: map[string]string{
				"DATABASE_PASSWORD": "env_password", 
				"DATABASE_HOST":     "env_host",  
			},
			wantErr: false,
			assertFunc: func(t *testing.T, cfg *Config) {
				if cfg.Database.Password != "env_password" {
					t.Errorf("expected ENV password, got '%s'", cfg.Database.Password)
				}
				if cfg.Database.Host != "env_host" {
					t.Errorf("expected ENV host, got '%s'", cfg.Database.Host)
				}
				if cfg.Database.User != "yaml_user" {
					t.Errorf("expected YAML user, got '%s'", cfg.Database.User)
				}
			},
		},
		{
			name:        "Invalid YAML",
			yamlContent: invalidYAML,
			envVars:     nil,
			wantErr:     true,
			assertFunc:  nil, 
		},
		{
			name:        "Missing configuration file",
			yamlContent: "",
			envVars:     nil,
			wantErr:     true,
			assertFunc:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			
			tempDir := t.TempDir()

			if tt.yamlContent != "" {
				err := os.WriteFile(filepath.Join(tempDir, "config.yaml"), []byte(tt.yamlContent), 0644)
				if err != nil {
					t.Fatalf("failed to write temp config: %v", err)
				}
			}

			for key, val := range tt.envVars {
				os.Setenv(key, val)
				defer os.Unsetenv(key)
			}

			cfg, err := LoadConfig(tempDir)

			if (err != nil) != tt.wantErr {
				t.Errorf("LoadConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && tt.assertFunc != nil {
				tt.assertFunc(t, cfg)
			}
		})
	}
}


type dsnGenerator interface {
	DSN() string
}

func TestDSN(t *testing.T) {
	tests := []struct {
		name     string
		config   dsnGenerator 
		expected string
	}{
		{
			name: "Postgres DSN",
			config: &DbConfig{
				Host:     "localhost",
				Port:     "5432",
				User:     "pguser",
				Password: "pgpassword",
				Name:   "pgdb",
				SSLMode:  "disable",
			},
			expected: "postgres://pguser:pgpassword@localhost:5432/pgdb?sslmode=disable",
		},
		{
			name: "RabbitMQ DSN",
			config: &RabbitmqConfig{
				Host:     "rabbit-host",
				Port:     "5672",
				User:     "rbuser",
				Password: "rbpassword",
			},
			expected: "amqp://rbuser:rbpassword@rabbit-host:5672/",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.config.DSN()
			if result != tt.expected {
				t.Errorf("expected DSN '%s', got '%s'", tt.expected, result)
			}
		})
	}
}