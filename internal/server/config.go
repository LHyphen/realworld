package server

import (
	"fmt"
	"github.com/LHyphen/realworld/internal/conf"
	"gopkg.in/yaml.v3"
	"os"
)

func NewConfig(flagconf string) (*conf.Bootstrap, error) {
	data, err := os.ReadFile(flagconf)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	cfg := &conf.Bootstrap{}
	err = yaml.Unmarshal(data, cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal yaml: %w", err)
	}

	return cfg, nil
}
