package config

import (
	"strings"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

const envPath = ".env"

func Init(lg zerolog.Logger) *Config {
	if err := godotenv.Load(envPath); err != nil {
		lg.Warn().Err(err).Msg(".env not found; relying on environment variables")
	}

	v := viper.New()
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	bindEnvVars(v)
	log.Debug().Interface("viper", v).Msg("loaded viper env")
	log.Debug().Msgf("loaded viper env=%+v", v)
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		lg.Panic().Err(err).Msg("could not unmarshal environment config")
	}

	lg.Info().Msg("configuration loaded from environment variables")
	return &cfg
}

func bindEnvVars(v *viper.Viper) {
	v.BindEnv("postgres.host", "DB_HOST")
	v.BindEnv("postgres.port", "DB_PORT")
	v.BindEnv("postgres.user", "DB_USER")
	v.BindEnv("postgres.password", "DB_PASSWORD")
	v.BindEnv("postgres.name", "DB_NAME")

	v.BindEnv("http.address", "HTTP_ADDRESS")
	v.BindEnv("http.timeout", "HTTP_TIMEOUT")
	v.BindEnv("http.idle_timeout", "HTTP_IDLE_TIMEOUT")
}
