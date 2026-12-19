package grpc

type Config struct {
	Port int `yaml:"port" env:"GRPC_PORT"`
}
