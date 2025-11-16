package team

import (
	"errors"
	"net/http"

	"github.com/K1la/avito-tech-internship/internal/dto"
	teamService "github.com/K1la/avito-tech-internship/internal/service/team"
	"github.com/gin-gonic/gin"
)

// POST /team/add
func (h *Handler) CreateTeam(c *gin.Context) {
	var req dto.CreateTeamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Error().Err(err).Msg("failed to bind create team request")
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse(dto.ErrorCodeNotFound, err.Error()))
		return
	}
	h.log.Debug().Interface("req", req).Msg("create team request received")

	team, err := h.service.CreateTeam(c.Request.Context(), req)
	if err != nil {
		h.log.Error().Err(err).Msg("failed to create team")

		if errors.Is(err, teamService.ErrTeamExists) {
			c.JSON(http.StatusBadRequest, dto.NewErrorResponse(dto.ErrorCodeTeamExists, dto.MSGTeamNameExists))
			return
		}

		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(dto.ErrorCodeNotFound, err.Error()))
		return
	}

	// Convert model to DTO
	teamDTO := dto.ModelToTeamDTO(team)
	c.JSON(http.StatusCreated, dto.TeamResponse{Team: teamDTO})
}

// GET /team/get
func (h *Handler) GetTeam(c *gin.Context) {
	teamName := c.Query("team_name")
	if teamName == "" {
		h.log.Debug().Msg("team_name is required")
		c.JSON(http.StatusBadRequest, dto.NewErrorResponse(dto.ErrorCodeNotFound, dto.MSGTeamNameRequired))
		return
	}
	h.log.Debug().Interface("req", c.Request).Msgf("get team request teamname=%s", teamName)

	team, err := h.service.GetTeam(c.Request.Context(), teamName)
	if err != nil {
		h.log.Error().Err(err).Msg("failed to get team")

		if errors.Is(err, teamService.ErrTeamNotFound) {
			c.JSON(http.StatusNotFound, dto.NewErrorResponse(dto.ErrorCodeNotFound, dto.MSGResourceNotFound))
			return
		}

		c.JSON(http.StatusInternalServerError, dto.NewErrorResponse(dto.ErrorCodeNotFound, err.Error()))
		return
	}

	// Convert model to DTO and wrap in response
	teamDTO := dto.ModelToTeamDTO(team)
	c.JSON(http.StatusOK, dto.TeamResponse{Team: teamDTO})
}
