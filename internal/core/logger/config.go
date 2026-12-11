package core_logger

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Level     string `envconfig:"LEVEL" required:"true"`
	Directory string `envconfig:"DIRECTORY" required:"true"`
}

func NewConfigMust() Config {
	var cfg Config

	if err := envconfig.Process("LOG", &cfg); err != nil {
		panic(fmt.Errorf("process envconfig: %w", err))
	}

	return cfg
}
