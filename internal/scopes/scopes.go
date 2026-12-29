package scopes

import "github.com/malpa222/qlink/internal/config"

type Input struct{}

func List() (*config.Config, error) {
	return config.Load()
}
