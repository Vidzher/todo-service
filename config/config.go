package config

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	HTTP     http
	Notifier notifier
	Logger   logger
	Importer importer
}

type http struct {
	Address         string        `envconfig:"HTTP_ADDRESS" required:"true"`
	ShutdownTimeout time.Duration `envconfig:"HTTP_SHUTDOWN_TIMEOUT" required:"true"`
	OpTimeout       time.Duration `envconfig:"HTTP_OP_TIMEOUT" required:"true"`
	TasksPath       string        `envconfig:"HTTP_JSON_TASKS_PATH" required:"true"`
	UsersPath       string        `envconfig:"HTTP_JSON_USERS_PATH" required:"true"`
	CacheTTL        time.Duration `envconfig:"HTTP_CACHE_TTL" default:"180s"`

	ProfilerAddr string `envconfig:"HTTP_PROFILING_ADDRESS" default:":6060"`
}

type notifier struct {
	WorkersCount int           `envconfig:"NOTIFIER_WORKERS_COUNT" required:"true"`
	Ticker       time.Duration `envconfig:"NOTIFIER_TICKER" default:"60s"`
}

type logger struct {
	Level     string `envconfig:"LOG_LEVEL" required:"true"`
	Directory string `envconfig:"LOG_DIRECTORY" required:"true"`
}

type importer struct {
	Limit int `envconfig:"IMPORTER_GROUP_LIMIT" required:"true"`
}

func NewConfigMust() Config {
	var cfg Config

	if err := envconfig.Process("", &cfg); err != nil {
		panic(fmt.Errorf("process envconfig: %w", err))
	}

	return cfg
}
