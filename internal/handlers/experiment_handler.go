package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/ko4garM/CW_DEVOPS/internal/services"
)

type ExperimentHandler struct {
	service *services.ExperimentService
}

func NewExperimentHandler(service *services.ExperimentService) *ExperimentHandler {
	return &ExperimentHandler{service: service}
}

type createExperimentRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

func (h *ExperimentHandler) Create(c *gin.Context) {
	var request createExperimentRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	experiment, err := h.service.Create(request.Name, request.Description)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, experiment)
}

func (h *ExperimentHandler) GetAll(c *gin.Context) {
	experiments, err := h.service.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get experiments"})
		return
	}

	c.JSON(http.StatusOK, experiments)
}

func (h *ExperimentHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid experiment ID"})
		return
	}

	experiment, err := h.service.GetByID(uint(id))
	if errors.Is(err, services.ErrExperimentNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "experiment not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get experiment"})
		return
	}

	c.JSON(http.StatusOK, experiment)
}

func (h *ExperimentHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid experiment ID"})
		return
	}

	err = h.service.Delete(uint(id))
	if errors.Is(err, services.ErrExperimentNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "experiment not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete experiment"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "experiment deleted successfully"})
}
