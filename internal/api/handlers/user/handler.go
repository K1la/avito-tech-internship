package user

import (
	"context"

	"github.com/K1la/avito-tech-internship/internal/dto"
	"github.com/K1la/avito-tech-internship/internal/models"
	"github.com/rs/zerolog"
)

type Handler struct {
	service Service
	log     zerolog.Logger
}

func New(s Service, l zerolog.Logger) *Handler {
	return &Handler{service: s, log: l}
}

type Service interface {
	SetUserActive(ctx context.Context, req dto.SetIsActiveRequest) (*models.User, error)
	GetUserReviews(ctx context.Context, userID string) ([]*models.PullRequest, error)
}
