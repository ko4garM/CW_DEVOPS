package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/ko4garM/CW_DEVOPS/internal/services"
)

type ComparisonHandler struct {
	service *services.ComparisonService
}

func NewComparisonHandler(service *services.ComparisonService) *ComparisonHandler {
	return &ComparisonHandler{service: service}
}

func (h *ComparisonHandler) Compare(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid experiment ID"})
		return
	}

	comparison, err := h.service.Compare(uint(id))

	if errors.Is(err, services.ErrExperimentNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "experiment not found"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to compare results"})
		return
	}

	c.JSON(http.StatusOK, comparison)
}
