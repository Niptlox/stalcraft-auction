package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Database struct {
		DSN string `yaml:"dsn"`
	} `yaml:"database"`
	Kafka struct {
		Brokers       []string `yaml:"brokers"`
		HistoryTopic  string   `yaml:"history_topic"`
		ResultTopic   string   `yaml:"result_topic"`
		ResultGroupID string   `yaml:"result_group_id"`
		GroupID       string   `yaml:"group_id"`
	} `yaml:"kafka"`
	Redis struct {
		Addr    string `yaml:"addr"`
		DB      int    `yaml:"db"`
		RateKey string `yaml:"rate_key"`
	} `yaml:"redis"`
	API struct {
		GRPCAddr    string `yaml:"grpc_addr"`
		GRPCTarget  string `yaml:"grpc_target"`
		HTTPAddr    string `yaml:"http_addr"`
		SwaggerPath string `yaml:"swagger_path"`
		ItemsPath   string `yaml:"items_path"`
	} `yaml:"api"`
	Stalcraft struct {
		Region            string `yaml:"region"`
		RequestsPerMinute int    `yaml:"requests_per_minute"`
	} `yaml:"stalcraft"`
}

func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		cfg.Database.DSN = dsn
	}
	if addr := os.Getenv("REDIS_ADDR"); addr != "" {
		cfg.Redis.Addr = addr
	}
	if broker := os.Getenv("KAFKA_BROKER"); broker != "" && len(cfg.Kafka.Brokers) > 0 {
		cfg.Kafka.Brokers = []string{broker}
	}
	if len(cfg.Kafka.Brokers) == 0 ||
		cfg.Kafka.HistoryTopic == "" ||
		cfg.Kafka.GroupID == "" || cfg.Kafka.ResultTopic == "" || cfg.Kafka.ResultGroupID == "" ||
		cfg.Kafka.ResultTopic == cfg.Kafka.HistoryTopic {
		return nil, fmt.Errorf("valid distinct Kafka topics and group IDs required")
	}
	return &cfg, nil
}

func Path() string {
	if path := os.Getenv("CONFIG_PATH"); path != "" {
		return path
	}
	return "config.yaml"
}
