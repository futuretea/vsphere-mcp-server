package config_test

import (
	"strings"
	"testing"

	"github.com/spf13/viper"

	"github.com/futuretea/vsphere-mcp-server/pkg/core/config"
)

func TestLoadConfigDefaults(t *testing.T) {
	cfg, err := config.LoadConfig("", viper.New())
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if cfg.Port != 0 {
		t.Fatalf("expected port 0, got %d", cfg.Port)
	}
	if cfg.Listen != "127.0.0.1" {
		t.Fatalf("expected listen 127.0.0.1, got %q", cfg.Listen)
	}
	if cfg.LogLevel != "info" {
		t.Fatalf("expected log_level info, got %q", cfg.LogLevel)
	}
	if cfg.VSphere.Insecure {
		t.Fatal("expected vSphere certificate validation by default")
	}
}

func TestLoadConfigWildcardListen(t *testing.T) {
	t.Setenv("MCP_PORT", "8080")
	t.Setenv("MCP_LISTEN", "0.0.0.0")
	cfg, err := config.LoadConfig("", viper.New())
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if cfg.GetListenAddress() != "0.0.0.0:8080" {
		t.Fatalf("expected wildcard listen address, got %q", cfg.GetListenAddress())
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     config.StaticConfig
		wantSub string
	}{
		{name: "wildcard HTTP listener", cfg: config.StaticConfig{Port: 8080, LogLevel: "info", Listen: "0.0.0.0"}},
		{name: "IPv4 loopback", cfg: config.StaticConfig{Port: 8080, LogLevel: "info", Listen: "127.0.0.1"}},
		{name: "IPv6 loopback", cfg: config.StaticConfig{Port: 8080, LogLevel: "info", Listen: "::1"}},
		{name: "localhost", cfg: config.StaticConfig{Port: 8080, LogLevel: "info", Listen: "localhost"}},
		{name: "IPv4 unicast", cfg: config.StaticConfig{Port: 8080, LogLevel: "info", Listen: "10.0.0.5"}},
		{name: "IPv6 unicast", cfg: config.StaticConfig{Port: 8080, LogLevel: "info", Listen: "2001:db8::5"}},
		{name: "hostname", cfg: config.StaticConfig{Port: 8080, LogLevel: "info", Listen: "mcp.example.test"}},
		{
			name:    "bad port",
			cfg:     config.StaticConfig{Port: 70000, LogLevel: "info", Listen: "127.0.0.1"},
			wantSub: "port must be between",
		},
		{
			name:    "empty listen",
			cfg:     config.StaticConfig{Port: 8080, LogLevel: "info", Listen: " "},
			wantSub: "listen must be set",
		},
		{
			name:    "bad log level",
			cfg:     config.StaticConfig{Port: 0, LogLevel: "nope", Listen: "127.0.0.1"},
			wantSub: "invalid log_level",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if tt.wantSub == "" {
				if err != nil {
					t.Fatalf("Validate() error = %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantSub) {
				t.Fatalf("Validate() error = %v, want substring %q", err, tt.wantSub)
			}
		})
	}
}

func TestGetListenAddress(t *testing.T) {
	tests := []struct {
		name string
		cfg  config.StaticConfig
		want string
	}{
		{name: "stdio", cfg: config.StaticConfig{Port: 0, Listen: "127.0.0.1"}, want: ""},
		{name: "IPv4", cfg: config.StaticConfig{Port: 8080, Listen: "127.0.0.1"}, want: "127.0.0.1:8080"},
		{name: "wildcard", cfg: config.StaticConfig{Port: 8080, Listen: "0.0.0.0"}, want: "0.0.0.0:8080"},
		{name: "hostname", cfg: config.StaticConfig{Port: 8080, Listen: "localhost"}, want: "localhost:8080"},
		{name: "IPv6", cfg: config.StaticConfig{Port: 8080, Listen: "::1"}, want: "[::1]:8080"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.cfg.GetListenAddress(); got != tt.want {
				t.Fatalf("GetListenAddress() = %q, want %q", got, tt.want)
			}
		})
	}
}
