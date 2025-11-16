package user

import (
	"context"
	"github.com/K1la/avito-tech-internship/internal/models"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

type Service struct {
	users RepoUser
	log   zerolog.Logger
}

func New(u RepoUser, l zerolog.Logger) *Service {
	return &Service{
		users: u,
		log:   l,
	}
}

type RepoUser interface {
	GetByID(ctx context.Context, userID uuid.UUID) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	GetAssignedPRs(ctx context.Context, userID uuid.UUID) ([]*models.PullRequest, error)
}
