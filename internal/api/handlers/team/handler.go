package team

import (
	"context"

	"github.com/K1la/avito-tech-internship/internal/models"

	"github.com/K1la/avito-tech-internship/internal/dto"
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
	CreateTeam(ctx context.Context, req dto.CreateTeamRequest) (*models.Team, error)
	GetTeam(ctx context.Context, teamName string) (*models.Team, error)
}
