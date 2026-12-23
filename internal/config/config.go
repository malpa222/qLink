package config

import (
	"os"

	"go.yaml.in/yaml/v4"
)

const Filenamm = "qlink.yaml"

type Config struct {
	Scopes map[string]Scope `yaml:"scopes"`
}

type Scope struct {
	Description string   `yaml:"description"`
	Patterns    []string `yaml:"patterns"`
}

func Load() (*Config, error) {
	file, err := os.Open(Filenamm)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var cfg Config

	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)

	err = decoder.Decode(&cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, err
}
