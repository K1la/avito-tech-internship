package pr

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/K1la/avito-tech-internship/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var ErrPRNotFound = errors.New("pr not found")

// Exists checks if a PR exists
func (r *Postgres) Exists(ctx context.Context, prID uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM pull_requests WHERE pull_request_id = $1)`

	var exists bool
	err := r.db.QueryRow(ctx, query, prID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check if PR exists: %w", err)
	}

	return exists, nil
}

// GetByID retrieves a PR by ID with its reviewers
func (r *Postgres) GetByID(ctx context.Context, prID uuid.UUID) (*models.PullRequest, error) {
	// Get PR basic info
	query := `
		SELECT 
			pull_request_id,
			pull_request_name,
			author_id,
			status,
			created_at,
			merged_at
		FROM pull_requests
		WHERE pull_request_id = $1
	`

	var pr models.PullRequest
	var prUUIDDB, authorUUID uuid.UUID
	var mergedAt *time.Time

	err := r.db.QueryRow(ctx, query, prID).Scan(
		&prUUIDDB,
		&pr.Name,
		&authorUUID,
		&pr.Status,
		&pr.CreatedAt,
		&mergedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPRNotFound
		}
		return nil, fmt.Errorf("failed to get PR by id: %w", err)
	}

	pr.ID = prUUIDDB.String()
	pr.AuthorID = authorUUID.String()
	pr.MergedAt = mergedAt

	// Get reviewers
	reviewersQuery := `
		SELECT reviewer_id
		FROM pr_reviewers
		WHERE pull_request_id = $1
		ORDER BY order_index
	`

	rows, err := r.db.Query(ctx, reviewersQuery, prID)
	if err != nil {
		return nil, fmt.Errorf("failed to get reviewers: %w", err)
	}
	defer rows.Close()

	var reviewers []string
	for rows.Next() {
		var reviewerUUID uuid.UUID
		if err = rows.Scan(&reviewerUUID); err != nil {
			return nil, fmt.Errorf("failed to scan reviewer: %w", err)
		}
		reviewers = append(reviewers, reviewerUUID.String())
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating reviewers: %w", err)
	}

	pr.Reviewers = reviewers
	return &pr, nil
}

// SetMerged marks a PR as merged
func (r *Postgres) SetMerged(ctx context.Context, prID uuid.UUID) (*time.Time, error) {
	query := `
		UPDATE pull_requests
		SET status = 'MERGED', merged_at = NOW()
		WHERE pull_request_id = $1 AND status != 'MERGED'
		RETURNING merged_at
	`

	var mergedAt time.Time
	err := r.db.QueryRow(ctx, query, prID).Scan(&mergedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// PR might already be merged, get the existing merged_at
			getQuery := `
				SELECT merged_at
				FROM pull_requests
				WHERE pull_request_id = $1
			`
			var mergedAtPtr *time.Time
			err = r.db.QueryRow(ctx, getQuery, prID).Scan(&mergedAtPtr)
			if err != nil {
				return nil, ErrPRNotFound
			}
			if mergedAtPtr != nil {
				return mergedAtPtr, nil
			}
			return nil, ErrPRNotFound
		}
		return nil, fmt.Errorf("failed to set PR as merged: %w", err)
	}

	return &mergedAt, nil
}

// Create creates a new PR with assigned reviewers
func (r *Postgres) Create(ctx context.Context, prID, authorID uuid.UUID, prName string, assigned []uuid.UUID) (*models.PullRequest, error) {
	// Start transaction
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Insert PR
	insertPRQuery := `
		INSERT INTO pull_requests (pull_request_id, pull_request_name, author_id, status)
		VALUES ($1, $2, $3, 'OPEN')
		RETURNING created_at
	`

	var createdAt time.Time
	err = tx.QueryRow(ctx, insertPRQuery, prID, prName, authorID).Scan(&createdAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create PR: %w", err)
	}

	// Insert reviewers
	if len(assigned) > 0 {
		insertReviewerQuery := `
			INSERT INTO pr_reviewers (pull_request_id, reviewer_id, order_index)
			VALUES ($1, $2, $3)
		`

		for i, reviewerUUID := range assigned {
			if i >= 2 {
				break // Max 2 reviewers
			}
			_, err = tx.Exec(ctx, insertReviewerQuery, prID, reviewerUUID, i+1)
			if err != nil {
				return nil, fmt.Errorf("failed to assign reviewer: %w", err)
			}
		}
	}

	// Commit transaction
	if err = tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Build result - convert UUIDs to strings
	assignedStrings := make([]string, len(assigned))
	for i, u := range assigned {
		assignedStrings[i] = u.String()
	}

	pr := &models.PullRequest{
		ID:        prID.String(),
		Name:      prName,
		AuthorID:  authorID.String(),
		Status:    models.PullRequestStatusOpen,
		CreatedAt: createdAt,
		Reviewers: assignedStrings,
	}

	return pr, nil
}

// ReplaceReviewer replaces a reviewer in a PR
func (r *Postgres) ReplaceReviewer(ctx context.Context, prID, oldUserID, newReviewerID uuid.UUID) error {
	// Get the order_index of the old reviewer
	var orderIndex int
	query := `
		SELECT order_index
		FROM pr_reviewers
		WHERE pull_request_id = $1 AND reviewer_id = $2
	`

	err := r.db.QueryRow(ctx, query, prID, oldUserID).Scan(&orderIndex)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("reviewer not found in PR")
		}
		return fmt.Errorf("failed to get reviewer order: %w", err)
	}

	// Проверка — нет ли уже reviewer'а с этим pull_request_id
	var exists bool
	checkQuery := `
        SELECT EXISTS(
            SELECT 1 FROM pr_reviewers WHERE pull_request_id = $1 AND reviewer_id = $2
        )
    `
	err = r.db.QueryRow(ctx, checkQuery, prID, newReviewerID).Scan(&exists)
	if err != nil {
		return fmt.Errorf("failed to check reviewer existence: %w", err)
	}
	if exists {
		return fmt.Errorf("reviewer already exists in this PR")
	}

	// Start transaction
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Delete old reviewer
	deleteQuery := `
		DELETE FROM pr_reviewers
		WHERE pull_request_id = $1 AND reviewer_id = $2
	`

	_, err = tx.Exec(ctx, deleteQuery, prID, oldUserID)
	if err != nil {
		return fmt.Errorf("failed to remove old reviewer: %w", err)
	}

	// Insert new reviewer with the same order_index
	insertQuery := `
		INSERT INTO pr_reviewers (pull_request_id, reviewer_id, order_index)
		VALUES ($1, $2, $3)
	`

	_, err = tx.Exec(ctx, insertQuery, prID, newReviewerID, orderIndex)
	if err != nil {
		return fmt.Errorf("failed to assign new reviewer: %w", err)
	}

	// Commit transaction
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
