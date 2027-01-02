package app

type DatabaseConfig struct {
	DSN string
}

type ServerConfig struct {
	Addr string
}

type Config struct {
	Database *DatabaseConfig
	Server   *ServerConfig
}

func NewConfig() *Config {
	return &Config{
		Database: &DatabaseConfig{
			DSN: "golang:golang123@tcp(localhost:3307)/belajargolang?parseTime=true",
		},
		Server: &ServerConfig{Addr: "localhost:8181"},
	}
}
