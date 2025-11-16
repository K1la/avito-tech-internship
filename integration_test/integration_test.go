package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	// Используем DTO для структур запросов и ответов
	"github.com/K1la/avito-tech-internship/internal/dto"
)

// Настройки для подключения к тестовому сервису
var (
	// По умолчанию порт 8081 из docker-compose.integration.yml
	baseURL    = "http://localhost:8081"
	httpClient = &http.Client{
		Timeout: 5 * time.Second,
	}
)

func init() {
	// Позволяет переопределить адрес через переменную окружения HTTP_ADDRESS
	if addr := os.Getenv("HTTP_ADDRESS"); addr != "" {
		baseURL = "http://localhost" + strings.TrimSpace(addr)
	}
}

// makeRequest - вспомогательная функция для выполнения HTTP запросов
func makeRequest(t *testing.T, method, path string, body interface{}, expectedStatus int, response interface{}) {
	t.Helper()

	var reqBody io.Reader
	if body != nil {
		bodyBytes, err := json.Marshal(body)
		require.NoError(t, err, "Failed to marshal request body")
		reqBody = bytes.NewBuffer(bodyBytes)
	}

	url := baseURL + path
	req, err := http.NewRequestWithContext(context.Background(), method, url, reqBody)
	require.NoError(t, err, "Failed to create request")
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	require.NoError(t, err, "Failed to send request to %s %s", method, path)
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	// Для повторного чтения
	resp.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	if expectedStatus != 0 {
		assert.Equal(t, expectedStatus, resp.StatusCode, "Unexpected status code for %s %s. Response body: %s", method, path, string(bodyBytes))
	}

	if response != nil {
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			err = json.Unmarshal(bodyBytes, response)
			require.NoError(t, err, "Failed to decode success response body for %s %s: %s", method, path, string(bodyBytes))
		} else if resp.StatusCode >= 400 {
			// Декодируем тело ошибки в предоставленную переменную 'response'
			err = json.Unmarshal(bodyBytes, response)
			if err == nil {
				// Если декодирование прошло успешно (response - это *dto.ErrorResponse), логируем
				if errResp, ok := response.(*dto.ErrorResponse); ok {
					t.Logf("Error response: Code=%s, Message=%s", errResp.Error.Code, errResp.Error.Message)
				}
			} else {
				t.Logf("Failed to decode error response body for %s %s: %s", method, path, string(bodyBytes))
			}
		}
	} else if resp.StatusCode >= 400 {
		var errResp dto.ErrorResponse
		if json.Unmarshal(bodyBytes, &errResp) == nil {
			t.Logf("Error response: Code=%s, Message=%s", errResp.Error.Code, errResp.Error.Message)
		}
	}
}

// TestPullRequestFlow - Основной интеграционный сценарий
func TestPullRequestFlow(t *testing.T) {
	const (
		teamName = "Avengers"
		// Для простоты используем явные UUID, чтобы их легко было проверить
		authorID = "f01c78e3-a83d-4c3e-8c3e-3298a0d922a1" // Iron Man (Активен)
		user1ID  = "b12d7d8e-324c-4e8c-a81d-b333a59822a1" // Captain America (Активен, кандидат 1)
		user2ID  = "c29e1d8e-324c-4e8c-a81d-c333a59822a1" // Thor (Активен, кандидат 2)
		user3ID  = "d32f4a5b-324c-4e8c-a81d-d333a59822a1" // Hulk (Активен, кандидат 3)
		// Исправленный UUID
		user4ID = "e44f5c6d-324c-4e8c-a81d-e333a59822a1" // Inactive User (Не активен)
		prID    = "a111b222-c333-d444-e555-f666a777b888" // Test PR ID
		prName  = "Add new feature: Unbeatable Iron Suit"
	)

	// 1. Создание команды с активными и неактивными участниками
	t.Run("CreateTeam_Success", func(t *testing.T) {
		req := dto.CreateTeamRequest{
			TeamName: teamName,
			Members: []dto.TeamMember{
				{UserID: authorID, Username: "Iron Man", IsActive: true},
				{UserID: user1ID, Username: "Captain America", IsActive: true},
				{UserID: user2ID, Username: "Thor", IsActive: true},
				{UserID: user3ID, Username: "Hulk", IsActive: true},
				{UserID: user4ID, Username: "Inactive User", IsActive: false},
			},
		}
		makeRequest(t, http.MethodPost, "/team/add", req, http.StatusCreated, nil)
	})

	var initialReviewers []string

	// 2. Создание PR -> Автоматическое назначение 2 активных ревьюеров
	t.Run("CreatePullRequest_Success", func(t *testing.T) {
		req := dto.CreateRequestPullRequest{
			PullRequestID:   prID,
			PullRequestName: prName,
			AuthorID:        authorID,
		}
		var resp dto.PullRequestResponse
		makeRequest(t, http.MethodPost, "/pullRequest/create", req, http.StatusCreated, &resp)

		assert.Equal(t, prID, resp.PR.PullRequestID)
		assert.Equal(t, "OPEN", resp.PR.Status)

		// Должно быть назначено 2 ревьюера (из 3 активных кандидатов: user1, user2, user3)
		assert.Len(t, resp.PR.AssignedReviewers, 2)
		initialReviewers = resp.PR.AssignedReviewers

		// Автор не должен быть ревьюером
		assert.NotContains(t, initialReviewers, authorID)
	})

	// 3. Проверка PR в списке ревью одного из назначенных
	t.Run("GetUserReviews_Success", func(t *testing.T) {
		reviewerID := initialReviewers[0]

		var resp dto.UserReviewsResponse
		makeRequest(t, http.MethodGet, "/users/getReview?user_id="+reviewerID, nil, http.StatusOK, &resp)

		assert.Equal(t, reviewerID, resp.UserID)
		assert.Len(t, resp.PullRequests, 1)
		assert.Equal(t, prID, resp.PullRequests[0].PullRequestID)
	})

	// 4. Переназначение первого ревьюера
	t.Run("ReassignReviewer_Success", func(t *testing.T) {
		oldReviewerID := initialReviewers[0]

		req := dto.ReassignReviewerRequest{
			PullRequestID: prID,
			OldUserID:     oldReviewerID,
		}
		var resp dto.ReassignReviewerResponse
		makeRequest(t, http.MethodPost, "/pullRequest/reassign", req, http.StatusOK, &resp)

		newReviewerID := resp.ReplacedBy

		// Новый ревьюер должен отличаться от старого и автора PR
		assert.NotEqual(t, oldReviewerID, newReviewerID)
		assert.NotEqual(t, authorID, newReviewerID)

		// Новый ревьюер должен быть в списке, старого не должно быть
		assert.Contains(t, resp.PR.AssignedReviewers, newReviewerID)
		assert.NotContains(t, resp.PR.AssignedReviewers, oldReviewerID)
	})

	// НОВЫЙ ШАГ (4.5): Деактивация пользователя, который был переназначен (теперь он свободен и активен).
	// Это гарантирует, что для Шага 6 не останется активных кандидатов.
	t.Run("Deactivate_ReplacedCandidate", func(t *testing.T) {
		replacedUserID := initialReviewers[0] // Пользователь, который был заменен на шаге 4

		req := dto.SetIsActiveRequest{
			UserID:   replacedUserID,
			IsActive: false,
		}
		var resp dto.UserResponse
		makeRequest(t, http.MethodPost, "/users/setIsActive", req, http.StatusOK, &resp)
		assert.False(t, resp.User.IsActive)
	})

	// 5. Деактивация второго ревьюера
	t.Run("SetUserInactive_Success", func(t *testing.T) {
		// Используем ID, который был назначен изначально и не был переназначен на шаге 4 (initialReviewers[1])
		reviewerID := initialReviewers[1]

		req := dto.SetIsActiveRequest{
			UserID:   reviewerID,
			IsActive: false,
		}
		var resp dto.UserResponse
		makeRequest(t, http.MethodPost, "/users/setIsActive", req, http.StatusOK, &resp)
		assert.False(t, resp.User.IsActive)
	})

	// 6. Попытка переназначения неактивного пользователя (теперь гарантированно должна завершиться ошибкой NO_CANDIDATE)
	t.Run("ReassignReviewer_NoCandidate", func(t *testing.T) {
		inactiveReviewerID := initialReviewers[1]

		req := dto.ReassignReviewerRequest{
			PullRequestID: prID,
			OldUserID:     inactiveReviewerID,
		}
		var errResp dto.ErrorResponse
		// Ожидаем StatusConflict (409) с кодом ошибки NO_CANDIDATE
		makeRequest(t, http.MethodPost, "/pullRequest/reassign", req, http.StatusConflict, &errResp)
		assert.Equal(t, dto.ErrorCodeNoCandidate, errResp.Error.Code)
	})

	// 7. Мерж PR
	t.Run("MergePullRequest_Success", func(t *testing.T) {
		req := dto.MergePullRequestRequest{
			PullRequestID: prID,
		}
		var resp dto.PullRequestResponse
		makeRequest(t, http.MethodPost, "/pullRequest/merge", req, http.StatusOK, &resp)

		assert.Equal(t, "MERGED", resp.PR.Status)
		assert.NotEmpty(t, resp.PR.MergedAt)
	})

	// 8. Попытка переназначения PR после мерджа
	t.Run("ReassignReviewer_MergedPR", func(t *testing.T) {

		// Проверка, что PR существует (должен быть 409)
		var prResp dto.ErrorResponse
		makeRequest(t, http.MethodPost, "/pullRequest/create", dto.CreateRequestPullRequest{
			PullRequestID:   prID,
			AuthorID:        authorID,
			PullRequestName: prName,
		}, http.StatusConflict, &prResp)
		assert.Equal(t, dto.ErrorCodePRExists, prResp.Error.Code, "Expected PR_EXISTS conflict on duplicate creation")

		req := dto.ReassignReviewerRequest{
			PullRequestID: prID,
			// Берем любой ID из initialReviewers, который был в PR на момент мерджа
			OldUserID: initialReviewers[1],
		}
		var errResp dto.ErrorResponse
		makeRequest(t, http.MethodPost, "/pullRequest/reassign", req, http.StatusConflict, &errResp)
		assert.Equal(t, dto.ErrorCodePRMerged, errResp.Error.Code)
	})
}

// TestErrorCases - Проверка специфических ошибок (конфликты, не найдено)
func TestErrorCases(t *testing.T) {
	const (
		teamName      = "ErrorTeam"
		authorID      = "11111111-1111-1111-1111-111111111111"
		prID          = "22222222-2222-2222-2222-222222222222"
		nonExistentID = "33333333-3333-3333-3333-333333333333"
	)

	// Создаем тестовые данные для конфликтов
	makeRequest(t, http.MethodPost, "/team/add", dto.CreateTeamRequest{
		TeamName: teamName,
		Members: []dto.TeamMember{
			{UserID: authorID, Username: "ErrUser", IsActive: true},
		},
	}, http.StatusCreated, nil)
	makeRequest(t, http.MethodPost, "/pullRequest/create", dto.CreateRequestPullRequest{
		PullRequestID:   prID,
		PullRequestName: "Existing PR",
		AuthorID:        authorID,
	}, http.StatusCreated, nil)

	// 1. Создание команды с существующим именем
	t.Run("CreateTeam_Conflict", func(t *testing.T) {
		req := dto.CreateTeamRequest{
			TeamName: teamName,
			Members:  []dto.TeamMember{{UserID: "44444444-4444-4444-4444-444444444444", Username: "NewUser", IsActive: true}},
		}
		var errResp dto.ErrorResponse
		makeRequest(t, http.MethodPost, "/team/add", req, http.StatusBadRequest, &errResp)
		assert.Equal(t, dto.ErrorCodeTeamExists, errResp.Error.Code)
	})

	// 2. Создание PR с существующим ID
	t.Run("CreatePullRequest_Conflict", func(t *testing.T) {
		req := dto.CreateRequestPullRequest{
			PullRequestID:   prID,
			PullRequestName: "Another PR",
			AuthorID:        authorID,
		}
		var errResp dto.ErrorResponse
		makeRequest(t, http.MethodPost, "/pullRequest/create", req, http.StatusConflict, &errResp)
		assert.Equal(t, dto.ErrorCodePRExists, errResp.Error.Code)
	})

	// 3. Получение несуществующей команды
	t.Run("GetTeam_NotFound", func(t *testing.T) {
		var errResp dto.ErrorResponse
		makeRequest(t, http.MethodGet, "/team/get?team_name=NonExistent", nil, http.StatusNotFound, &errResp)
		assert.Equal(t, dto.ErrorCodeNotFound, errResp.Error.Code)
	})
}
