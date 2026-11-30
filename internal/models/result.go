package models

import "time"

type Result struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	ExperimentID    uint      `gorm:"not null;index" json:"experiment_id"`
	Algorithm       string    `gorm:"not null" json:"algorithm"`
	InputSize       int64     `gorm:"not null" json:"input_size"`
	ExecutionTimeMs float64   `gorm:"not null" json:"execution_time_ms"`
	MemoryUsageMB   float64   `gorm:"not null" json:"memory_usage_mb"`
	Accuracy        float64   `gorm:"not null" json:"accuracy"`
	CreatedAt       time.Time `json:"created_at"`
}
