package simple

type Configuration struct {
	Name string
}

type Application struct {
	*Configuration
}

func NewApplication() *Application {
	return &Application{
		Configuration: &Configuration{
			Name: "Application test",
		},
	}
}

type DatabaseConfig struct {
	Host string
	Port int
}

type MailConfig struct {
	SMTP   string
	Sender string
}

type Config struct {
	Database *DatabaseConfig
	Mail     *MailConfig
}

func NewConfig() *Config {
	return &Config{
		Database: &DatabaseConfig{
			Host: "localhost",
			Port: 3306,
		},
		Mail: &MailConfig{
			SMTP: "smtp.gmail.com",
			Sender: "test@example.com",
		},
	}
}

