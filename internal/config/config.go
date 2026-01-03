package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Renames   map[string]string `yaml:"renames"`
	Ignore    []string          `yaml:"ignore"`
	IgnoreExt []string          `yaml:"ignore_ext"`

	Behavior struct {
		DropEmptyPatches bool `yaml:"drop_empty_patches"`
	} `yaml:"behavior"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
