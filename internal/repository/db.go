package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/K1la/avito-tech-internship/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
)

func NewDB(cfg *config.Config, log zerolog.Logger) *pgxpool.Pool {
	// Validate config values
	if cfg.Postgres.Host == "" {
		log.Fatal().Msg("postgres.host is required")
	}
	if cfg.Postgres.Port == "" {
		log.Fatal().Msg("postgres.port is required")
	}
	if cfg.Postgres.User == "" {
		log.Fatal().Msg("postgres.user is required")
	}
	if cfg.Postgres.Password == "" {
		log.Fatal().Msg("postgres.password is required")
	}
	if cfg.Postgres.Name == "" {
		log.Fatal().Msg("postgres.name is required")
	}

	dbString := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.Postgres.Host,
		cfg.Postgres.Port,
		cfg.Postgres.User,
		cfg.Postgres.Password,
		cfg.Postgres.Name,
	)

	log.Debug().Str("connection_string", fmt.Sprintf("host=%s port=%s user=%s password=*** dbname=%s sslmode=disable",
		cfg.Postgres.Host, cfg.Postgres.Port, cfg.Postgres.User, cfg.Postgres.Name)).Msg("connecting to database")

	cfgpg, err := pgxpool.ParseConfig(dbString)
	if err != nil {
		log.Fatal().Err(err).Str("connection_string", dbString).Msg("could not parse db connection string")
	}

	// Set connection pool settings
	cfgpg.MaxConns = 10
	cfgpg.MinConns = 2
	cfgpg.MaxConnLifetime = time.Hour
	cfgpg.MaxConnIdleTime = time.Minute * 30
	cfgpg.HealthCheckPeriod = time.Minute

	pool, err := pgxpool.NewWithConfig(context.Background(), cfgpg)
	if err != nil {
		log.Fatal().Err(err).Msg("could not create connection pool")
	}

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err = pool.Ping(ctx); err != nil {
		log.Fatal().Err(err).Msg("could not ping db")
	}

	log.Info().Msg("database connection pool established")

	return pool
}
