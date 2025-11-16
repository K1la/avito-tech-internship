package pr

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
	CreatePullRequest(ctx context.Context, req dto.CreateRequestPullRequest) (*models.PullRequest, error)
	ReassignReviewer(ctx context.Context, req dto.ReassignReviewerRequest) (*models.PullRequest, string, error)
	MergePullRequest(ctx context.Context, req dto.MergePullRequestRequest) (*models.PullRequest, error)
}
