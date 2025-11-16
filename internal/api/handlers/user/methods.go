package user

import (
	"net/http"

	"github.com/K1la/avito-tech-internship/internal/dto"
	"github.com/gin-gonic/gin"
)

// POST /users/setIsActive
func (h *Handler) SetUserActive(c *gin.Context) {
	var req dto.SetIsActiveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Error().Err(err).Msg("failed to bind set active user request")
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse(dto.ErrorCodeNotFound, err.Error()))
		return
	}
	h.log.Debug().Interface("req", req).Msg("set active user request")

	user, err := h.service.SetUserActive(c.Request.Context(), req)
	if err != nil {
		h.log.Error().Err(err).Msg("failed to set user active")
		c.JSON(http.StatusNotFound, dto.NewErrorResponse(dto.ErrorCodeNotFound, dto.MSGResourceNotFound))
		return
	}

	// Convert model to DTO
	userDTO := dto.ModelToUserDTO(user)
	c.JSON(http.StatusOK, dto.UserResponse{User: userDTO})
}

// GET /users/getReview
func (h *Handler) GetUserReviews(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse(dto.ErrorCodeNotFound, "user_id is required"))
		return
	}
	h.log.Debug().Interface("user_id", userID).Msg("get user reviews request")

	prs, err := h.service.GetUserReviews(c.Request.Context(), userID)
	if err != nil {
		h.log.Error().Err(err).Msg("failed to get user reviews")
		c.JSON(http.StatusNotFound, dto.NewErrorResponse(dto.ErrorCodeNotFound, dto.MSGResourceNotFound))
		return
	}

	// Convert models to DTO
	prsShort := make([]dto.PullRequestShort, len(prs))
	for i, pr := range prs {
		prsShort[i] = dto.ModelToPullRequestShortDTO(pr)
	}

	c.JSON(http.StatusOK, dto.UserReviewsResponse{
		UserID:       userID,
		PullRequests: prsShort,
	})
}
