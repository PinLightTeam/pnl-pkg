package http

import "time"

type Config struct {
	Port             int           `env:"PORT" yaml:"port"`
	AllowOrigins     []string      `env:"ALLOW_ORIGINS" yaml:"allow_origins" env-separator:","`
	AllowMethods     []string      `env:"ALLOW_METHODS" yaml:"allow_methods" env-separator:","`
	AllowHeaders     []string      `env:"ALLOW_HEADERS" yaml:"allow_headers" env-separator:","`
	AllowCredentials bool          `env:"ALLOW_CREDENTIALS" yaml:"allow_credentials" env-default:"true"`
	MaxAge           time.Duration `env:"MAX_AGE" yaml:"max_age" env-default:"12h"`
	Mode             string        `env:"GIN_MODE" yaml:"mode" env-default:"debug"`
}
