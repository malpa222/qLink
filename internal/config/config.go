package config

import (
	"errors"
	"fmt"
	"io"
	"os"

	"go.yaml.in/yaml/v4"
)

const Filename = "qlink.yaml"

type Config struct {
	Scopes map[string]Scope `yaml:"scopes" json:"scopes"`
}

type Scope struct {
	Description string   `yaml:"description" json:"description,omitempty"`
	Patterns    []string `yaml:"patterns" json:"patterns"`
}

func Init() error {
	file, err := os.OpenFile(Filename, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}

	_, err = file.WriteString("scopes: {}\n")

	return errors.Join(err, file.Close())
}

func Load() (*Config, error) {
	cfg := &Config{Scopes: make(map[string]Scope)}

	file, err := os.Open(Filename)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return nil, err
	}

	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)

	err = decoder.Decode(cfg)
	if errors.Is(err, io.EOF) {
		err = nil
	}
	if err := errors.Join(err, file.Close()); err != nil {
		return nil, fmt.Errorf("%s: %w", Filename, err)
	}

	if cfg.Scopes == nil {
		cfg.Scopes = make(map[string]Scope)
	}

	return cfg, nil
}

func ValidateScopes(names []string) error {
	if len(names) == 0 {
		return nil
	}

	cfg, err := Load()
	if err != nil {
		return err
	}

	for _, name := range names {
		if _, ok := cfg.Scopes[name]; !ok {
			return fmt.Errorf("unknown scope %q in %s", name, Filename)
		}
	}

	return nil
}
