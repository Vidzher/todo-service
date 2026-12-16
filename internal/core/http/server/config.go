package core_http_server

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Address         string        `envconfig:"ADDRESS" required:"true"`
	ShutdownTimeout time.Duration `envconfig:"SHUTDOWN_TIMEOUT" required:"true"`
	OpTimeout       time.Duration `envconfig:"OP_TIMEOUT" required:"true"`
	TasksPath       string        `envconfig:"JSON_TASKS_PATH" required:"true"`
	UsersPath       string        `envconfig:"JSON_USERS_PATH" required:"true"`
}

func NewConfigMust() Config {
	var cfg Config

	if err := envconfig.Process("HTTP", &cfg); err != nil {
		panic(fmt.Errorf("process envconfig: %w", err))
	}

	return cfg
}
