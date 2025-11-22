package config

import (
	"encoding/json"
	"os"
)

type ServerConfig struct {
	Host             string `json:"host"`
	Port             int    `json:"port"`
	Username         string `json:"username"`
	Password         string `json:"password,omitempty"`
	KeyFile          string `json:"key_file,omitempty"`
	NetworkInterface string `json:"network_interface"` // 默认网卡名称，如 eth0, ens33
}

type WrkConfig struct {
	URL         string `json:"url"`
	Threads     int    `json:"threads"`
	Connections int    `json:"connections"`
	Duration    string `json:"duration"`         // 如 30s, 1m
	Script      string `json:"script,omitempty"` // Lua脚本路径
	Latency     bool   `json:"latency"`          // 是否生成详细延迟报告
}

type Config struct {
	Servers []ServerConfig `json:"servers"`
	Wrk     WrkConfig      `json:"wrk"`
	Timeout int            `json:"timeout"` // SSH超时时间(秒)
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config Config
	err = json.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}

	// 设置默认值
	if config.Timeout == 0 {
		config.Timeout = 30
	}
	if config.Wrk.Threads == 0 {
		config.Wrk.Threads = 4
	}
	if config.Wrk.Connections == 0 {
		config.Wrk.Connections = 100
	}
	if config.Wrk.Duration == "" {
		config.Wrk.Duration = "30s"
	}
	if !config.Wrk.Latency {
		config.Wrk.Latency = true // 默认开启延迟报告
	}

	return &config, nil
}
