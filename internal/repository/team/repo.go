package team

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
)

type Postgres struct {
	db  *pgxpool.Pool
	log zerolog.Logger
}

func New(db *pgxpool.Pool, l zerolog.Logger) *Postgres {
	return &Postgres{db: db, log: l}
}
