package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/K1la/avito-tech-internship/internal/dto"
	"github.com/K1la/avito-tech-internship/internal/models"
	"github.com/google/uuid"
)

var (
	ErrUserNotFound  = errors.New("user not found")
	ErrInvalidUserID = errors.New("invalid user_id format")
)

func (s *Service) SetUserActive(ctx context.Context, req dto.SetIsActiveRequest) (*models.User, error) {
	userUUID, err := uuid.Parse(req.UserID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidUserID, err)
	}

	user, err := s.users.GetByID(ctx, userUUID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	user.IsActive = req.IsActive
	err = s.users.Update(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *Service) GetUserReviews(ctx context.Context, userID string) ([]*models.PullRequest, error) {
	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidUserID, err)
	}

	prs, err := s.users.GetAssignedPRs(ctx, userUUID)
	if err != nil {
		return nil, err
	}
	return prs, nil
}
