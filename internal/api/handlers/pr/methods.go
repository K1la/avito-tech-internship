package pr

import (
	"errors"
	"net/http"

	"github.com/K1la/avito-tech-internship/internal/dto"
	prService "github.com/K1la/avito-tech-internship/internal/service/pr"
	userService "github.com/K1la/avito-tech-internship/internal/service/user"
	"github.com/gin-gonic/gin"
)

// POST /pullRequest/create
func (h *Handler) CreatePullRequest(c *gin.Context) {
	var req dto.CreateRequestPullRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Error().Err(err).Msg("failed to bind pr req body")
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse(dto.ErrorCodeNotFound, err.Error()))
		return
	}
	h.log.Debug().Interface("req", req).Msg("create pr")

	pr, err := h.service.CreatePullRequest(c.Request.Context(), req)
	if err != nil {
		h.log.Error().Err(err).Msg("failed to create pr")

		if errors.Is(err, prService.ErrPRExists) {
			c.JSON(http.StatusConflict, dto.NewErrorResponse(dto.ErrorCodePRExists, "PR id already exists"))
			return
		}

		if errors.Is(err, prService.ErrPRNotFound) || errors.Is(err, userService.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, dto.NewErrorResponse(dto.ErrorCodeNotFound, dto.MSGResourceNotFound))
			return
		}

		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(dto.ErrorCodeNotFound, err.Error()))
		return
	}

	// Convert model to DTO
	prDTO := dto.ModelToPullRequestDTO(pr)
	c.JSON(http.StatusCreated, dto.PullRequestResponse{PR: prDTO})
}

// POST /pullRequest/merge
func (h *Handler) MergePullRequest(c *gin.Context) {
	var req dto.MergePullRequestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Error().Err(err).Msg("failed to bind pr req body")
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse(dto.ErrorCodeNotFound, err.Error()))
		return
	}
	h.log.Debug().Interface("req", req).Msg("merge pr")

	pr, err := h.service.MergePullRequest(c.Request.Context(), req)
	if err != nil {
		h.log.Error().Err(err).Msg("failed to merge pr")

		if errors.Is(err, prService.ErrPRNotFound) {
			c.JSON(http.StatusNotFound, dto.NewErrorResponse(dto.ErrorCodeNotFound, dto.MSGResourceNotFound))
			return
		}

		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(dto.ErrorCodeNotFound, err.Error()))
		return
	}

	// Convert model to DTO
	prDTO := dto.ModelToPullRequestDTO(pr)
	c.JSON(http.StatusOK, dto.PullRequestResponse{PR: prDTO})
}

// POST /pullRequest/reassign
func (h *Handler) ReassignReviewer(c *gin.Context) {
	var req dto.ReassignReviewerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Error().Err(err).Msg("failed to bind pr reassign req body")
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse(dto.ErrorCodeNotFound, err.Error()))
		return
	}
	h.log.Debug().Interface("req", req).Msg("reassign pr")

	pr, newReviewerID, err := h.service.ReassignReviewer(c.Request.Context(), req)
	if err != nil {
		h.log.Error().Err(err).Msg("failed to reassign pr")

		if errors.Is(err, prService.ErrPRNotFound) || errors.Is(err, userService.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, dto.NewErrorResponse(dto.ErrorCodeNotFound, dto.MSGResourceNotFound))
			return
		}

		if errors.Is(err, prService.ErrPRMerged) {
			c.JSON(http.StatusConflict, dto.NewErrorResponse(dto.ErrorCodePRMerged, "cannot reassign on merged PR"))
			return
		}

		if errors.Is(err, prService.ErrReviewerNotAssigned) {
			c.JSON(http.StatusConflict, dto.NewErrorResponse(dto.ErrorCodeNotAssigned, "reviewer is not assigned to this PR"))
			return
		}

		if errors.Is(err, prService.ErrNoCandidate) {
			c.JSON(http.StatusConflict, dto.NewErrorResponse(dto.ErrorCodeNoCandidate, "no active replacement candidate in team"))
			return
		}

		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(dto.ErrorCodeNotFound, err.Error()))
		return
	}

	// Convert model to DTO
	prDTO := dto.ModelToPullRequestDTO(pr)
	c.JSON(http.StatusOK, dto.ReassignReviewerResponse{
		PR:         prDTO,
		ReplacedBy: newReviewerID,
	})
}
