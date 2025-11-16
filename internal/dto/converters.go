package dto

import (
	"time"

	"github.com/K1la/avito-tech-internship/internal/models"
)

// ModelToPullRequestDTO converts models.PullRequest to dto.PullRequest
func ModelToPullRequestDTO(pr *models.PullRequest) PullRequest {
	dto := PullRequest{
		PullRequestID:     pr.ID,
		PullRequestName:   pr.Name,
		AuthorID:          pr.AuthorID,
		Status:            string(pr.Status),
		AssignedReviewers: pr.Reviewers,
	}

	//if !pr.CreatedAt.IsZero() {
	//	dto.CreatedAt = pr.CreatedAt.Format(time.RFC3339)
	//}

	if pr.MergedAt != nil {
		dto.MergedAt = pr.MergedAt.Format(time.RFC3339)
	}

	return dto
}

// ModelToPullRequestShortDTO converts models.PullRequest to dto.PullRequestShort
func ModelToPullRequestShortDTO(pr *models.PullRequest) PullRequestShort {
	return PullRequestShort{
		PullRequestID:   pr.ID,
		PullRequestName: pr.Name,
		AuthorID:        pr.AuthorID,
		Status:          string(pr.Status),
	}
}

// ModelToUserDTO converts models.User to dto.User
func ModelToUserDTO(u *models.User) User {
	return User{
		UserID:   u.ID,
		Username: u.Username,
		TeamName: u.TeamName,
		IsActive: u.IsActive,
	}
}

// ModelToTeamDTO converts models.Team to dto.Team
func ModelToTeamDTO(t *models.Team) Team {
	members := make([]TeamMember, len(t.Members))
	for i, m := range t.Members {
		members[i] = TeamMember{
			UserID:   m.ID,
			Username: m.Username,
			IsActive: m.IsActive,
		}
	}

	return Team{
		TeamName: t.Name,
		Members:  members,
	}
}
