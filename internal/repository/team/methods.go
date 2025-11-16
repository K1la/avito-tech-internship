package team

import (
	"context"
	"errors"
	"fmt"

	"github.com/K1la/avito-tech-internship/internal/models"
	teamService "github.com/K1la/avito-tech-internship/internal/service/team"
	"github.com/jackc/pgx/v5"
)

var ErrTeamNotFound = errors.New("team not found")

// Exists checks if a team exists
func (r *Postgres) Exists(ctx context.Context, teamName string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM teams WHERE team_name = $1)`

	var exists bool
	err := r.db.QueryRow(ctx, query, teamName).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check if team exists: %w", err)
	}

	return exists, nil
}

// Create creates a new team
func (r *Postgres) Create(ctx context.Context, teamName string) (*models.Team, error) {
	query := `
		INSERT INTO teams (team_name)
		VALUES ($1)
		RETURNING team_name
	`

	var name string
	err := r.db.QueryRow(ctx, query, teamName).Scan(&name)
	if err != nil {
		return nil, fmt.Errorf("failed to create team: %w", err)
	}

	return &models.Team{
		Name:    name,
		Members: []models.User{},
	}, nil
}

// GetByName retrieves a team by name
func (r *Postgres) GetByName(ctx context.Context, teamName string) (*models.Team, error) {
	query := `
		SELECT team_name
		FROM teams
		WHERE team_name = $1
	`

	var name string
	err := r.db.QueryRow(ctx, query, teamName).Scan(&name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTeamNotFound
		}
		return nil, fmt.Errorf("failed to get team by name: %w", err)
	}

	return &models.Team{
		Name:    name,
		Members: []models.User{},
	}, nil
}

// CreateWithMembers creates a team and upserts all members in a transaction
func (r *Postgres) CreateWithMembers(ctx context.Context, teamName string, members []teamService.MemberData) (*models.Team, error) {
	// Start transaction
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Insert team
	insertTeamQuery := `
		INSERT INTO teams (team_name)
		VALUES ($1)
		RETURNING team_name
	`

	var name string
	err = tx.QueryRow(ctx, insertTeamQuery, teamName).Scan(&name)
	if err != nil {
		return nil, fmt.Errorf("failed to create team: %w", err)
	}

	// Upsert members
	upsertUserQuery := `
		INSERT INTO users (user_id, username, team_name, is_active)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id) 
		DO UPDATE SET 
			username = EXCLUDED.username,
			team_name = EXCLUDED.team_name,
			is_active = EXCLUDED.is_active
	`

	for _, member := range members {
		_, err = tx.Exec(ctx, upsertUserQuery,
			member.UserID,
			member.Username,
			teamName,
			member.IsActive,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to upsert user %s: %w", member.UserID, err)
		}
	}

	// Commit transaction
	if err = tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return &models.Team{
		Name:    name,
		Members: []models.User{},
	}, nil
}
