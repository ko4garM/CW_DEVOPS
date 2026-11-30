package services

import (
	"errors"
	"strings"

	"github.com/ko4garM/CW_DEVOPS/internal/models"
	"github.com/ko4garM/CW_DEVOPS/internal/repository"
	"gorm.io/gorm"
)

var ErrExperimentNotFound = errors.New("experiment not found")

type ExperimentService struct {
	repo *repository.ExperimentRepository
}

func NewExperimentService(repo *repository.ExperimentRepository) *ExperimentService {
	return &ExperimentService{repo: repo}
}

func (s *ExperimentService) Create(name, description string) (*models.Experiment, error) {
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)

	if len(name) < 3 || len(name) > 100 {
		return nil, errors.New("name must contain from 3 to 100 characters")
	}

	if len(description) > 1000 {
		return nil, errors.New("description must not exceed 1000 characters")
	}

	experiment := &models.Experiment{
		Name:        name,
		Description: description,
	}

	if err := s.repo.Create(experiment); err != nil {
		return nil, err
	}

	return experiment, nil
}

func (s *ExperimentService) GetAll() ([]models.Experiment, error) {
	return s.repo.FindAll()
}

func (s *ExperimentService) GetByID(id uint) (*models.Experiment, error) {
	experiment, err := s.repo.FindByID(id)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrExperimentNotFound
	}

	return experiment, err
}

func (s *ExperimentService) Delete(id uint) error {
	rowsAffected, err := s.repo.Delete(id)
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrExperimentNotFound
	}

	return nil
}
