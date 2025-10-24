package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/cto-new/modbus-simulator/internal/generator"
	"github.com/cto-new/modbus-simulator/internal/register"
	"gopkg.in/yaml.v3"
)

type ProtocolType string

const (
	ProtocolTCP ProtocolType = "tcp"
	ProtocolRTU ProtocolType = "rtu"
)

type TCPConfig struct {
	Address string `json:"address" yaml:"address"`
	Port    int    `json:"port" yaml:"port"`
}

type RTUConfig struct {
	Device   string `json:"device" yaml:"device"`
	BaudRate int    `json:"baud_rate" yaml:"baud_rate"`
	DataBits int    `json:"data_bits" yaml:"data_bits"`
	StopBits int    `json:"stop_bits" yaml:"stop_bits"`
	Parity   string `json:"parity" yaml:"parity"`
}

type RegisterConfig struct {
	Block     register.Block   `json:"block" yaml:"block"`
	Generator generator.Config `json:"generator" yaml:"generator"`
}

type ServerConfig struct {
	Name      string           `json:"name" yaml:"name"`
	Protocol  ProtocolType     `json:"protocol" yaml:"protocol"`
	SlaveID   byte             `json:"slave_id" yaml:"slave_id"`
	TCP       *TCPConfig       `json:"tcp,omitempty" yaml:"tcp,omitempty"`
	RTU       *RTUConfig       `json:"rtu,omitempty" yaml:"rtu,omitempty"`
	Registers []RegisterConfig `json:"registers" yaml:"registers"`
}

type Config struct {
	Version string         `json:"version" yaml:"version"`
	Servers []ServerConfig `json:"servers" yaml:"servers"`
}

func Load(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("无法读取配置文件: %w", err)
	}

	var cfg Config

	ext := filepath.Ext(filename)
	if ext == ".yaml" || ext == ".yml" {
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return nil, fmt.Errorf("无法解析 YAML 配置: %w", err)
		}
	} else {
		if err := json.Unmarshal(data, &cfg); err != nil {
			return nil, fmt.Errorf("无法解析 JSON 配置: %w", err)
		}
	}

	return &cfg, nil
}

func (c *Config) Save(filename string) error {
	var data []byte
	var err error

	ext := filepath.Ext(filename)
	if ext == ".yaml" || ext == ".yml" {
		data, err = yaml.Marshal(c)
		if err != nil {
			return fmt.Errorf("无法序列化 YAML 配置: %w", err)
		}
	} else {
		data, err = json.MarshalIndent(c, "", "  ")
		if err != nil {
			return fmt.Errorf("无法序列化 JSON 配置: %w", err)
		}
	}

	if err := os.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("无法写入配置文件: %w", err)
	}

	return nil
}

func DefaultConfig() *Config {
	return &Config{
		Version: "1.0",
		Servers: []ServerConfig{
			{
				Name:     "默认 TCP 服务器",
				Protocol: ProtocolTCP,
				SlaveID:  1,
				TCP: &TCPConfig{
					Address: "0.0.0.0",
					Port:    502,
				},
				Registers: []RegisterConfig{},
			},
		},
	}
}
