package pr

import (
	"context"
	"time"

	"github.com/K1la/avito-tech-internship/internal/models"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

type Service struct {
	prs   RepoPR
	users RepoUser
	log   zerolog.Logger
}

func New(pr RepoPR, u RepoUser, l zerolog.Logger) *Service {
	return &Service{
		prs:   pr,
		users: u,
		log:   l,
	}
}

type RepoPR interface {
	Exists(ctx context.Context, prID uuid.UUID) (bool, error)
	GetByID(ctx context.Context, prID uuid.UUID) (*models.PullRequest, error)
	SetMerged(ctx context.Context, prID uuid.UUID) (*time.Time, error)
	Create(ctx context.Context, prID, authorID uuid.UUID, prName string, assigned []uuid.UUID) (*models.PullRequest, error)
	ReplaceReviewer(ctx context.Context, prID, oldUserID, newReviewerID uuid.UUID) error
}

type RepoUser interface {
	GetByID(ctx context.Context, userID uuid.UUID) (*models.User, error)
	GetActiveInTeam(ctx context.Context, teamName string, excludeUserIDs []uuid.UUID) ([]models.User, error)
}
