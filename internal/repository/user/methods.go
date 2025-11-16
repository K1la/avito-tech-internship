package user

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/K1la/avito-tech-internship/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var ErrUserNotFound = errors.New("user not found")

// GetByID retrieves a user by ID
func (r *Postgres) GetByID(ctx context.Context, userID uuid.UUID) (*models.User, error) {
	query := `
		SELECT user_id, username, team_name, is_active
		FROM users
		WHERE user_id = $1
	`

	var user models.User
	var userUUIDDB uuid.UUID
	err := r.db.QueryRow(ctx, query, userID).Scan(
		&userUUIDDB,
		&user.Username,
		&user.TeamName,
		&user.IsActive,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	user.ID = userUUIDDB.String()
	return &user, nil
}

// Update updates a user
func (r *Postgres) Update(ctx context.Context, user *models.User) error {
	userUUID, err := uuid.Parse(user.ID)
	if err != nil {
		return fmt.Errorf("invalid user_id format in model: %w", err)
	}

	query := `
		UPDATE users
		SET username = $1, team_name = $2, is_active = $3
		WHERE user_id = $4
	`

	result, err := r.db.Exec(ctx, query,
		user.Username,
		user.TeamName,
		user.IsActive,
		userUUID,
	)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrUserNotFound
	}

	return nil
}

// GetAssignedPRs retrieves all PRs assigned to a user as reviewer
func (r *Postgres) GetAssignedPRs(ctx context.Context, userID uuid.UUID) ([]*models.PullRequest, error) {
	query := `
		SELECT 
			pr.pull_request_id,
			pr.pull_request_name,
			pr.author_id,
			pr.status,
			pr.created_at,
			pr.merged_at
		FROM pull_requests pr
		INNER JOIN pr_reviewers prr ON pr.pull_request_id = prr.pull_request_id
		WHERE prr.reviewer_id = $1
		ORDER BY pr.created_at DESC
	`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get assigned PRs: %w", err)
	}
	defer rows.Close()

	var prs []*models.PullRequest
	for rows.Next() {
		var pr models.PullRequest
		var prUUID, authorUUID uuid.UUID
		var mergedAt *time.Time

		err = rows.Scan(
			&prUUID,
			&pr.Name,
			&authorUUID,
			&pr.Status,
			&pr.CreatedAt,
			&mergedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan PR: %w", err)
		}

		pr.ID = prUUID.String()
		pr.AuthorID = authorUUID.String()
		pr.MergedAt = mergedAt

		prs = append(prs, &pr)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating PRs: %w", err)
	}

	return prs, nil
}

// Upsert creates or updates a user
func (r *Postgres) Upsert(ctx context.Context, userID uuid.UUID, username, teamName string, isActive bool) error {
	query := `
		INSERT INTO users (user_id, username, team_name, is_active)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id) 
		DO UPDATE SET 
			username = EXCLUDED.username,
			team_name = EXCLUDED.team_name,
			is_active = EXCLUDED.is_active
	`

	_, err := r.db.Exec(ctx, query,
		userID,
		username,
		teamName,
		isActive,
	)
	if err != nil {
		return fmt.Errorf("failed to upsert user: %w", err)
	}

	return nil
}

// GetTeamByName retrieves all users in a team
func (r *Postgres) GetTeamByName(ctx context.Context, name string) ([]models.User, error) {
	query := `
		SELECT user_id, username, team_name, is_active
		FROM users
		WHERE team_name = $1
		ORDER BY username
	`

	rows, err := r.db.Query(ctx, query, name)
	if err != nil {
		return nil, fmt.Errorf("failed to get team members: %w", err)
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		var userUUID uuid.UUID

		err = rows.Scan(
			&userUUID,
			&user.Username,
			&user.TeamName,
			&user.IsActive,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}

		user.ID = userUUID.String()
		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating users: %w", err)
	}

	return users, nil
}

// GetActiveInTeam retrieves active users in a team, excluding a specific user
func (r *Postgres) GetActiveInTeam(ctx context.Context, teamName string, excludeUserIDs []uuid.UUID) ([]models.User, error) {
	query := `
		SELECT user_id, username, team_name, is_active
		FROM users
		WHERE team_name = $1 
		  AND is_active = true 
		  AND user_id != ALL($2)
		ORDER BY username
	`

	rows, err := r.db.Query(ctx, query, teamName, excludeUserIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to get active users in team: %w", err)
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		var userUUID uuid.UUID

		err = rows.Scan(
			&userUUID,
			&user.Username,
			&user.TeamName,
			&user.IsActive,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}

		user.ID = userUUID.String()
		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating users: %w", err)
	}

	return users, nil
}
