package services

import (
	"errors"
	"strings"

	"github.com/ko4garM/CW_DEVOPS/internal/models"
	"github.com/ko4garM/CW_DEVOPS/internal/repository"
	"gorm.io/gorm"
)

type ResultService struct {
	repo *repository.ExperimentRepository
}

func NewResultService(repo *repository.ExperimentRepository) *ResultService {
	return &ResultService{repo: repo}
}

func (s *ResultService) Create(
	experimentID uint,
	algorithm string,
	inputSize int64,
	executionTimeMs float64,
	memoryUsageMB float64,
	accuracy float64,
) (*models.Result, error) {
	algorithm = strings.TrimSpace(algorithm)

	if algorithm == "" || len(algorithm) > 100 {
		return nil, errors.New("algorithm must contain from 1 to 100 characters")
	}

	if inputSize <= 0 {
		return nil, errors.New("input size must be greater than zero")
	}

	if executionTimeMs < 0 {
		return nil, errors.New("execution time cannot be negative")
	}

	if memoryUsageMB < 0 {
		return nil, errors.New("memory usage cannot be negative")
	}

	if accuracy < 0 || accuracy > 100 {
		return nil, errors.New("accuracy must be between 0 and 100")
	}

	_, err := s.repo.FindByID(experimentID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrExperimentNotFound
	}
	if err != nil {
		return nil, err
	}

	result := &models.Result{
		ExperimentID:    experimentID,
		Algorithm:       algorithm,
		InputSize:       inputSize,
		ExecutionTimeMs: executionTimeMs,
		MemoryUsageMB:   memoryUsageMB,
		Accuracy:        accuracy,
	}

	if err := s.repo.CreateResult(result); err != nil {
		return nil, err
	}

	return result, nil
}

func (s *ResultService) GetAll(experimentID uint) ([]models.Result, error) {
	_, err := s.repo.FindByID(experimentID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrExperimentNotFound
	}
	if err != nil {
		return nil, err
	}
	return s.repo.FindResults(experimentID)
}
