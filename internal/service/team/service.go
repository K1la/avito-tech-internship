package team

import (
	"context"

	"github.com/K1la/avito-tech-internship/internal/models"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

type Service struct {
	teams RepoTeam
	users RepoUser
	log   zerolog.Logger
}

func New(t RepoTeam, u RepoUser, l zerolog.Logger) *Service {
	return &Service{
		users: u,
		teams: t,
		log:   l,
	}
}

type RepoTeam interface {
	Exists(ctx context.Context, teamName string) (bool, error)
	Create(ctx context.Context, teamName string) (*models.Team, error)
	CreateWithMembers(ctx context.Context, teamName string, members []models.MemberData) (*models.Team, error)
	GetByName(ctx context.Context, teamName string) (*models.Team, error)
}

type RepoUser interface {
	Upsert(ctx context.Context, userID uuid.UUID, username, teamName string, isActive bool) error
	GetTeamByName(ctx context.Context, name string) ([]models.User, error)
}
