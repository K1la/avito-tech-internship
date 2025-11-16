package user

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/K1la/avito-tech-internship/internal/dto"
	"github.com/K1la/avito-tech-internship/internal/models"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
)

type FakeRepoUser struct {
	UserResult        *models.User
	AssignedPRsResult []*models.PullRequest
	GetErr            error
	UpdateErr         error
	AssignedPRErr     error
}

func (f *FakeRepoUser) GetByID(ctx context.Context, userID uuid.UUID) (*models.User, error) {
	if f.GetErr != nil {
		return nil, f.GetErr
	}
	return f.UserResult, nil
}
func (f *FakeRepoUser) Update(ctx context.Context, user *models.User) error {
	return f.UpdateErr
}
func (f *FakeRepoUser) GetAssignedPRs(ctx context.Context, userID uuid.UUID) ([]*models.PullRequest, error) {
	if f.AssignedPRErr != nil {
		return nil, f.AssignedPRErr
	}
	return f.AssignedPRsResult, nil
}

// ----------- TEST CASES ------------

func TestSetUserActive_OK(t *testing.T) {
	id := uuid.New()
	u := &models.User{ID: id.String(), IsActive: false}
	repo := &FakeRepoUser{UserResult: u}
	s := New(repo, zerolog.New(io.Discard))
	req := dto.SetIsActiveRequest{UserID: id.String(), IsActive: true}
	res, err := s.SetUserActive(context.Background(), req)
	assert.NoError(t, err)
	assert.NotNil(t, res)
	assert.True(t, res.IsActive)
}

func TestSetUserActive_UpdateError(t *testing.T) {
	id := uuid.New()
	u := &models.User{ID: id.String(), IsActive: false}
	repo := &FakeRepoUser{UserResult: u, UpdateErr: errors.New("upd fail")}
	s := New(repo, zerolog.New(io.Discard))
	req := dto.SetIsActiveRequest{UserID: id.String(), IsActive: true}
	res, err := s.SetUserActive(context.Background(), req)
	assert.Error(t, err)
	assert.Nil(t, res)
}

func TestGetUserReviews_AssignedPRError(t *testing.T) {
	id := uuid.New()
	repo := &FakeRepoUser{AssignedPRErr: errors.New("fetch pr fail")}
	s := New(repo, zerolog.New(io.Discard))
	_, err := s.GetUserReviews(context.Background(), id.String())
	assert.Error(t, err)
}

func TestGetUserReviews_OK(t *testing.T) {
	id := uuid.New()
	pr := &models.PullRequest{ID: uuid.New().String()}
	repo := &FakeRepoUser{AssignedPRsResult: []*models.PullRequest{pr}}
	s := New(repo, zerolog.New(io.Discard))
	reviews, err := s.GetUserReviews(context.Background(), id.String())
	assert.NoError(t, err)
	assert.Len(t, reviews, 1)
}
