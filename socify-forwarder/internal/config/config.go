package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Agent struct {
		ID   string `yaml:"id"`
		Name string `yaml:"name"`
		Org  string `yaml:"org"`
	} `yaml:"agent"`

	Master struct {
		URL     string `yaml:"url"`
		APIKey  string `yaml:"api_key"`
		Timeout string `yaml:"timeout"`
	} `yaml:"master"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}
