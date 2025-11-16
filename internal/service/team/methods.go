package team

import (
	"context"
	"errors"
	"fmt"

	"github.com/K1la/avito-tech-internship/internal/dto"
	"github.com/K1la/avito-tech-internship/internal/models"
	"github.com/google/uuid"
)

var (
	ErrTeamExists   = errors.New("team already exists")
	ErrTeamNotFound = errors.New("team not found")
	ErrMembersEmpty = errors.New("members empty")
)

func (s *Service) CreateTeam(ctx context.Context, req dto.CreateTeamRequest) (*models.Team, error) {
	exists, err := s.teams.Exists(ctx, req.TeamName)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrTeamExists
	}

	if len(req.Members) == 0 {
		return nil, ErrMembersEmpty
	}
	// Parse member IDs to UUIDs
	members := make([]models.MemberData, 0, len(req.Members))
	for _, m := range req.Members {
		userUUID, err := uuid.Parse(m.UserID)
		if err != nil {
			return nil, fmt.Errorf("invalid user_id format for user %s: %w", m.UserID, err)
		}
		members = append(members, models.MemberData{
			UserID:   userUUID,
			Username: m.Username,
			IsActive: m.IsActive,
		})
	}

	// Create team and upsert all members in a single transaction
	team, err := s.teams.CreateWithMembers(ctx, req.TeamName, members)
	if err != nil {
		return nil, err
	}

	usrs := make([]models.User, 0, len(req.Members))
	for _, m := range req.Members {
		usrs = append(usrs, models.User{
			ID:       m.UserID,
			Username: m.Username,
			TeamName: team.Name,
			IsActive: m.IsActive,
		})
	}
	team.Members = usrs

	return team, nil
}

func (s *Service) GetTeam(ctx context.Context, teamName string) (*models.Team, error) {
	t, err := s.teams.GetByName(ctx, teamName)
	if err != nil {
		return nil, ErrTeamNotFound
	}

	members, err := s.users.GetTeamByName(ctx, t.Name)
	if err != nil {
		return nil, err
	}

	t.Members = members
	return t, nil
}
