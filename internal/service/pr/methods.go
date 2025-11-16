package pr

import (
	"context"
	"errors"
	"fmt"
	"math/rand"

	"github.com/K1la/avito-tech-internship/internal/dto"
	"github.com/K1la/avito-tech-internship/internal/models"
	"github.com/K1la/avito-tech-internship/internal/service/user"
	"github.com/google/uuid"
)

var (
	ErrPRExists            = errors.New("pr already exists")
	ErrPRNotFound          = errors.New("pr not found")
	ErrPRMerged            = errors.New("pr is already merged")
	ErrReviewerNotAssigned = errors.New("reviewer is not assigned")
	ErrNoCandidate         = errors.New("no available candidate in team")
)

func (s *Service) CreatePullRequest(ctx context.Context, req dto.CreateRequestPullRequest) (*models.PullRequest, error) {
	prUUID, err := uuid.Parse(req.PullRequestID)
	if err != nil {
		return nil, fmt.Errorf("invalid pull_request_id format: %w", err)
	}

	authorUUID, err := uuid.Parse(req.AuthorID)
	if err != nil {
		return nil, fmt.Errorf("invalid author_id format: %w", err)
	}

	exists, err := s.prs.Exists(ctx, prUUID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrPRExists
	}

	author, err := s.users.GetByID(ctx, authorUUID)
	if err != nil {
		if errors.Is(err, user.ErrUserNotFound) {
			return nil, user.ErrUserNotFound
		}
		return nil, err
	}

	authorIDUUID, err := uuid.Parse(author.ID)
	if err != nil {
		return nil, fmt.Errorf("invalid author.ID format: %w", err)
	}

	candidates, err := s.users.GetActiveInTeam(ctx, author.TeamName, []uuid.UUID{authorIDUUID})
	if err != nil {
		return nil, err
	}

	assignedUUIDs := pickReviewers(candidates, 2)

	pr, err := s.prs.Create(ctx, prUUID, authorUUID, req.PullRequestName, assignedUUIDs)
	if err != nil {
		return nil, err
	}

	// Convert UUIDs back to strings for response
	assignedStrings := make([]string, len(assignedUUIDs))
	for i, u := range assignedUUIDs {
		assignedStrings[i] = u.String()
	}
	pr.Reviewers = assignedStrings
	return pr, nil
}

func pickReviewers(users []models.User, count int) []uuid.UUID {
	if len(users) == 0 {
		return nil
	}

	// Parse user IDs to UUIDs
	userUUIDs := make([]uuid.UUID, 0, len(users))
	for _, u := range users {
		userUUID, err := uuid.Parse(u.ID)
		if err != nil {
			continue // Skip invalid UUIDs
		}
		userUUIDs = append(userUUIDs, userUUID)
	}

	if len(userUUIDs) == 0 {
		return nil
	}

	if len(userUUIDs) <= count {
		return userUUIDs
	}

	// Create a copy to avoid mutating the original slice
	usersCopy := make([]uuid.UUID, len(userUUIDs))
	copy(usersCopy, userUUIDs)

	rand.Shuffle(len(usersCopy), func(i, j int) {
		usersCopy[i], usersCopy[j] = usersCopy[j], usersCopy[i]
	})

	return usersCopy[:count]
}

func (s *Service) MergePullRequest(ctx context.Context, req dto.MergePullRequestRequest) (*models.PullRequest, error) {
	prUUID, err := uuid.Parse(req.PullRequestID)
	if err != nil {
		return nil, fmt.Errorf("invalid pull_request_id format: %w", err)
	}

	pr, err := s.prs.GetByID(ctx, prUUID)
	if err != nil {
		return nil, ErrPRNotFound
	}

	if pr.Status == models.PullRequestStatusMerged {
		return pr, nil
	}

	prIDUUID, err := uuid.Parse(pr.ID)
	if err != nil {
		return nil, fmt.Errorf("invalid pr.ID format: %w", err)
	}

	mergedAt, err := s.prs.SetMerged(ctx, prIDUUID)
	if err != nil {
		return nil, err
	}

	pr.Status = models.PullRequestStatusMerged
	pr.MergedAt = mergedAt

	return pr, nil
}

func (s *Service) ReassignReviewer(ctx context.Context, req dto.ReassignReviewerRequest) (*models.PullRequest, string, error) {
	prUUID, err := uuid.Parse(req.PullRequestID)
	if err != nil {
		return nil, "", fmt.Errorf("invalid pull_request_id format: %w", err)
	}

	oldUserUUID, err := uuid.Parse(req.OldUserID)
	if err != nil {
		return nil, "", fmt.Errorf("invalid old_user_id format: %w", err)
	}

	pr, err := s.prs.GetByID(ctx, prUUID)
	if err != nil {
		return nil, "", ErrPRNotFound
	}

	if pr.Status == models.PullRequestStatusMerged {
		return nil, "", ErrPRMerged
	}

	if !contains(pr.Reviewers, req.OldUserID) {
		return nil, "", ErrReviewerNotAssigned
	}

	oldUser, err := s.users.GetByID(ctx, oldUserUUID)
	if err != nil {
		if errors.Is(err, user.ErrUserNotFound) {
			return nil, "", user.ErrUserNotFound
		}
		return nil, "", ErrPRNotFound
	}

	var secondReviewerID string
	for _, reviewerID := range pr.Reviewers {
		if reviewerID != oldUser.ID {
			secondReviewerID = reviewerID
			break
		}
	}

	excludedUserUUIDs := make([]uuid.UUID, 0, 4)

	if secondReviewerID != "" {
		secondReviewerUUID, err := uuid.Parse(secondReviewerID)
		if err != nil {
			return nil, "", fmt.Errorf("invalid secondReviewerID format: %w", err)
		}
		excludedUserUUIDs = append(excludedUserUUIDs, secondReviewerUUID)
	}

	oldUserIDUUID, err := uuid.Parse(oldUser.ID)
	if err != nil {
		return nil, "", fmt.Errorf("invalid oldUser.ID format: %w", err)
	}

	authorUUID, err := uuid.Parse(pr.AuthorID)
	if err != nil {
		return nil, "", fmt.Errorf("invalid author.ID format: %w", err)
	}
	excludedUserUUIDs = append(excludedUserUUIDs, oldUserIDUUID, authorUUID)

	candidates, err := s.users.GetActiveInTeam(ctx, oldUser.TeamName, excludedUserUUIDs)
	if err != nil {
		return nil, "", err
	}

	if len(candidates) == 0 {
		return nil, "", ErrNoCandidate
	}

	newReviewerList := pickReviewers(candidates, 1)
	if len(newReviewerList) == 0 {
		return nil, "", ErrNoCandidate
	}

	newReviewerUUID := newReviewerList[0]

	err = s.prs.ReplaceReviewer(ctx, prUUID, oldUserUUID, newReviewerUUID)
	if err != nil {
		return nil, "", err
	}

	newReviewerStr := newReviewerUUID.String()
	pr.Reviewers = replace(pr.Reviewers, oldUser.ID, newReviewerStr)

	return pr, newReviewerStr, nil
}

func contains(s []string, str string) bool {
	for _, v := range s {
		if v == str {
			return true
		}
	}
	return false
}

func replace(s []string, old, new string) []string {
	for i := range s {
		if s[i] == old {
			s[i] = new
		}
	}
	return s
}
