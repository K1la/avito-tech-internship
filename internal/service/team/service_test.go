package team

import (
	"context"
	"io"
	"testing"

	"github.com/K1la/avito-tech-internship/internal/dto"
	"github.com/K1la/avito-tech-internship/internal/models"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
)

type fakeRepoTeam struct {
	exists bool
}

func (f *fakeRepoTeam) Exists(ctx context.Context, name string) (bool, error) {
	return f.exists, nil
}

func (f *fakeRepoTeam) Create(ctx context.Context, name string) (*models.Team, error) {
	return &models.Team{Name: name, Members: []models.User{}}, nil
}

func (f *fakeRepoTeam) CreateWithMembers(ctx context.Context, name string, members []models.MemberData) (*models.Team, error) {
	// Имитируем успешное создание с одним участником по тз
	if len(members) == 0 {
		return nil, assert.AnError // или errors.New("members empty")
	}
	users := make([]models.User, 0, len(members))
	for _, m := range members {
		users = append(users, models.User{ID: m.UserID.String(), Username: m.Username, TeamName: name, IsActive: true})
	}
	return &models.Team{Name: name, Members: users}, nil
}

func (f *fakeRepoTeam) GetByName(ctx context.Context, name string) (*models.Team, error) {
	return &models.Team{Name: name, Members: []models.User{}}, nil
}

type fakeRepoUser struct{}

func (f *fakeRepoUser) GetActiveInTeam(ctx context.Context, team string, exclude []uuid.UUID) ([]models.User, error) {
	return nil, nil
}
func (f *fakeRepoUser) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	return &models.User{ID: id.String(), TeamName: "avito", IsActive: true}, nil
}
func (f *fakeRepoUser) Upsert(ctx context.Context, userID uuid.UUID, username string, teamName string, isActive bool) error {
	return nil
}
func (f *fakeRepoUser) GetTeamByName(ctx context.Context, name string) ([]models.User, error) {
	return []models.User{}, nil
}

func TestCreateTeam_AlreadyExists(t *testing.T) {
	svc := New(&fakeRepoTeam{exists: true}, &fakeRepoUser{}, zerolog.New(io.Discard))
	req := dto.CreateTeamRequest{TeamName: "avito"}
	team, err := svc.CreateTeam(context.Background(), req)
	assert.Nil(t, team)
	assert.ErrorIs(t, err, ErrTeamExists)
}

func TestCreateTeam_OK(t *testing.T) {
	svc := New(&fakeRepoTeam{exists: false}, &fakeRepoUser{}, zerolog.New(io.Discard))
	req := dto.CreateTeamRequest{
		TeamName: "newteam",
		Members: []dto.TeamMember{
			{
				UserID:   uuid.New().String(),
				Username: "user1",
				IsActive: true,
			},
		},
	}
	team, err := svc.CreateTeam(context.Background(), req)
	assert.NoError(t, err)
	assert.NotNil(t, team)
	assert.Equal(t, "newteam", team.Name)
	assert.Len(t, team.Members, 1)
}
