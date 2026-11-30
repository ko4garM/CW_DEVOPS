package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/ko4garM/CW_DEVOPS/internal/services"
)

type ResultHandler struct {
	service *services.ResultService
}

func NewResultHandler(service *services.ResultService) *ResultHandler {
	return &ResultHandler{service: service}
}

type createResultRequest struct {
	Algorithm       string  `json:"algorithm" binding:"required"`
	InputSize       int64   `json:"input_size" binding:"required"`
	ExecutionTimeMs float64 `json:"execution_time_ms"`
	MemoryUsageMB   float64 `json:"memory_usage_mb"`
	Accuracy        float64 `json:"accuracy"`
}

func (h *ResultHandler) Create(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid experiment ID"})
		return
	}

	var request createResultRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	result, err := h.service.Create(
		uint(id),
		request.Algorithm,
		request.InputSize,
		request.ExecutionTimeMs,
		request.MemoryUsageMB,
		request.Accuracy,
	)

	if errors.Is(err, services.ErrExperimentNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "experiment not found"})
		return
	}

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, result)
}

func (h *ResultHandler) GetAll(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid experiment ID"})
		return
	}

	results, err := h.service.GetAll(uint(id))
	if errors.Is(err, services.ErrExperimentNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "experiment not found"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get results"})
		return
	}

	c.JSON(http.StatusOK, results)
}
