package dto

import (
	"testing"
	"time"

	"github.com/K1la/avito-tech-internship/internal/models"
	"github.com/stretchr/testify/assert"
)

func TestModelToPullRequestDTO(t *testing.T) {
	merged := time.Now()
	pr := &models.PullRequest{
		ID:        "1",
		Name:      "Test PR",
		AuthorID:  "a1",
		Status:    models.PullRequestStatusOpen,
		Reviewers: []string{"r1", "r2"},
		MergedAt:  &merged,
	}
	dto := ModelToPullRequestDTO(pr)
	assert.Equal(t, pr.ID, dto.PullRequestID)
	assert.Equal(t, pr.Name, dto.PullRequestName)
	assert.Equal(t, pr.AuthorID, dto.AuthorID)
	assert.Equal(t, string(pr.Status), dto.Status)
	assert.Equal(t, pr.Reviewers, dto.AssignedReviewers)
	assert.Equal(t, merged.Format(time.RFC3339), dto.MergedAt)
}

func TestModelToPullRequestShortDTO(t *testing.T) {
	pr := &models.PullRequest{
		ID:       "123",
		Name:     "Short PR",
		AuthorID: "u4",
		Status:   models.PullRequestStatusMerged,
	}
	dto := ModelToPullRequestShortDTO(pr)
	assert.Equal(t, pr.ID, dto.PullRequestID)
	assert.Equal(t, pr.Name, dto.PullRequestName)
	assert.Equal(t, pr.AuthorID, dto.AuthorID)
	assert.Equal(t, string(pr.Status), dto.Status)
}

func TestModelToUserDTO(t *testing.T) {
	u := &models.User{
		ID:       "u1",
		Username: "Ivan",
		TeamName: "Avito",
		IsActive: true,
	}
	dto := ModelToUserDTO(u)
	assert.Equal(t, u.ID, dto.UserID)
	assert.Equal(t, u.Username, dto.Username)
	assert.Equal(t, u.TeamName, dto.TeamName)
	assert.Equal(t, u.IsActive, dto.IsActive)
}

func TestModelToTeamDTO(t *testing.T) {
	team := &models.Team{
		Name: "Backend",
		Members: []models.User{
			{ID: "u1", Username: "A", IsActive: true},
			{ID: "u2", Username: "B", IsActive: false},
		},
	}
	dto := ModelToTeamDTO(team)
	assert.Equal(t, "Backend", dto.TeamName)
	assert.Len(t, dto.Members, 2)
	assert.Equal(t, "u1", dto.Members[0].UserID)
	assert.Equal(t, "A", dto.Members[0].Username)
	assert.True(t, dto.Members[0].IsActive)
}
