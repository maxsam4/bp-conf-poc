package types

import "time"

type GatewayConfig struct {
	Server     ServerConfig     `yaml:"server"`
	Sidecars   []SidecarConfig  `yaml:"sidecars"`
	Validation ValidationConfig `yaml:"validation"`
	Benchmark  BenchmarkConfig  `yaml:"benchmark"`
}

type SidecarAppConfig struct {
	Server    ServerConfig    `yaml:"server"`
	Bor       BorConfig       `yaml:"bor"`
	Benchmark BenchmarkConfig `yaml:"benchmark"`
}

type ServerConfig struct {
	Host         string        `yaml:"host"`
	Port         int           `yaml:"port"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
}

type SidecarConfig struct {
	Name    string `yaml:"name"`
	Address string `yaml:"address"`
}

type ValidationConfig struct {
	MinTxSize int `yaml:"min_tx_size"`
	MaxTxSize int `yaml:"max_tx_size"`
}

type BorConfig struct {
	IPCPath           string        `yaml:"ipc_path"`
	Timeout           time.Duration `yaml:"timeout"`
	ReconnectInterval time.Duration `yaml:"reconnect_interval"`
}

type BenchmarkConfig struct {
	Enabled bool `yaml:"enabled"`
}
