package config

import (
	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	App struct {
		Name    string `yaml:"name" env:"APP_NAME" env-default:"Upwrk"`
		Version string `yaml:"version" env:"APP_VERSION" env-default:"1.0.0"`
	}
	HTTP struct {
		Port string `yaml:"port" env:"HTTP_PORT" env-default:"8080"`
	}
	Log struct {
		Level string `yaml:"log_level" env:"LOG_LEVEL" env-default:"debug"`
	}
	SQLite struct {
		URL string `env:"SQLITE_URL" env-default:"./data/database.sqlite?_foreign_keys=on&_journal_mode=WAL"`
	}
}

// NewConfig returns app config.
func NewConfig() (*Config, error) {
	cfg := &Config{}

	_ = cleanenv.ReadConfig("./config/config.yml", cfg)
	//if err != nil {
	//	return nil, fmt.Errorf("config error: %w", err)
	//}

	err := cleanenv.ReadEnv(cfg)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}
