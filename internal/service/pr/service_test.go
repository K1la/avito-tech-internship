package pr

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/K1la/avito-tech-internship/internal/dto"
	"github.com/K1la/avito-tech-internship/internal/models"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
)

// моковые реализации, все необходимые методы/интерфейсы реализованы

type fakeRepoPR struct {
	oldUserID string
}

func (f *fakeRepoPR) Exists(ctx context.Context, prID uuid.UUID) (bool, error) {
	return true, nil
}
func (f *fakeRepoPR) GetByID(ctx context.Context, prID uuid.UUID) (*models.PullRequest, error) {
	// reviewers = []oldUserID] — будет совпадение!
	return &models.PullRequest{
		ID:        prID.String(),
		AuthorID:  uuid.New().String(),
		Reviewers: []string{f.oldUserID},
	}, nil
}
func (f *fakeRepoPR) SetMerged(ctx context.Context, prID uuid.UUID) (*time.Time, error) {
	return nil, nil
}
func (f *fakeRepoPR) Create(ctx context.Context, prID, authorID uuid.UUID, name string, asg []uuid.UUID) (*models.PullRequest, error) {
	return &models.PullRequest{ID: prID.String()}, nil
}
func (f *fakeRepoPR) ReplaceReviewer(ctx context.Context, prID, old, new uuid.UUID) error { return nil }

type fakeRepoUser struct{}

func (f *fakeRepoUser) GetByID(ctx context.Context, userID uuid.UUID) (*models.User, error) {
	return &models.User{ID: userID.String(), IsActive: true}, nil
}
func (f *fakeRepoUser) GetActiveInTeam(ctx context.Context, team string, exclude []uuid.UUID) ([]models.User, error) {
	return nil, nil // кандидатов нет
}

func TestReassignReviewer_NoCandidate(t *testing.T) {
	oldUID := uuid.New().String()
	svc := New(&fakeRepoPR{oldUserID: oldUID}, &fakeRepoUser{}, zerolog.New(io.Discard))
	req := dto.ReassignReviewerRequest{
		PullRequestID: uuid.New().String(),
		OldUserID:     oldUID,
	}
	prRes, newReviewer, err := svc.ReassignReviewer(context.Background(), req)
	assert.ErrorIs(t, err, ErrNoCandidate)
	assert.Nil(t, prRes)
	assert.Empty(t, newReviewer)
}
