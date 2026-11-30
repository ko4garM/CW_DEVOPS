package repository

import (
	"github.com/ko4garM/CW_DEVOPS/internal/models"
	"gorm.io/gorm"
)

type ExperimentRepository struct {
	db *gorm.DB
}

func NewExperimentRepository(db *gorm.DB) *ExperimentRepository {
	return &ExperimentRepository{db: db}
}

func (r *ExperimentRepository) Create(experiment *models.Experiment) error {
	return r.db.Create(experiment).Error
}

func (r *ExperimentRepository) FindAll() ([]models.Experiment, error) {
	var experiments []models.Experiment

	err := r.db.Order("created_at DESC").Find(&experiments).Error
	return experiments, err
}

func (r *ExperimentRepository) FindByID(id uint) (*models.Experiment, error) {
	var experiment models.Experiment

	err := r.db.Preload("Results").First(&experiment, id).Error
	if err != nil {
		return nil, err
	}

	return &experiment, nil
}

func (r *ExperimentRepository) Delete(id uint) (int64, error) {
	result := r.db.Delete(&models.Experiment{}, id)
	return result.RowsAffected, result.Error
}

func (r *ExperimentRepository) CreateResult(result *models.Result) error {
	return r.db.Create(result).Error
}

func (r *ExperimentRepository) FindResults(experimentID uint) ([]models.Result, error) {
	var results []models.Result

	err := r.db.
		Where("experiment_id = ?", experimentID).
		Order("created_at DESC").
		Find(&results).Error

	return results, err
}
