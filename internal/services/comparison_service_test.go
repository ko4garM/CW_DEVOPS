package services_test

import (
	"testing"

	"github.com/ko4garM/CW_DEVOPS/internal/database"
	"github.com/ko4garM/CW_DEVOPS/internal/repository"
	"github.com/ko4garM/CW_DEVOPS/internal/services"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("failed to get SQL database: %v", err)
	}

	sqlDB.SetMaxOpenConns(1)

	if err := database.Migrate(db); err != nil {
		t.Fatalf("failed to migrate test database: %v", err)
	}

	return db
}

func TestComparisonServiceCompare(t *testing.T) {
	db := setupTestDB(t)

	repo := repository.NewExperimentRepository(db)
	experimentService := services.NewExperimentService(repo)
	resultService := services.NewResultService(repo)
	comparisonService := services.NewComparisonService(repo)

	experiment, err := experimentService.Create(
		"Sorting test",
		"Test comparison of sorting algorithms",
	)
	if err != nil {
		t.Fatalf("failed to create experiment: %v", err)
	}

	testResults := []struct {
		algorithm string
		inputSize int64
		time      float64
		memory    float64
		accuracy  float64
	}{
		{"QuickSort", 100000, 10, 4, 100},
		{"QuickSort", 100000, 14, 6, 100},
		{"MergeSort", 100000, 16, 5, 100},
		{"HeapSort", 100000, 20, 3, 100},
		{"QuickSort", 200000, 25, 8, 99},
		{"MergeSort", 200000, 22, 7, 100},
	}

	for _, result := range testResults {
		_, err := resultService.Create(
			experiment.ID,
			result.algorithm,
			result.inputSize,
			result.time,
			result.memory,
			result.accuracy,
		)
		if err != nil {
			t.Fatalf("failed to create result: %v", err)
		}
	}

	comparison, err := comparisonService.Compare(experiment.ID)
	if err != nil {
		t.Fatalf("comparison failed: %v", err)
	}

	if len(comparison.Comparisons) != 2 {
		t.Fatalf("expected 2 input-size groups, got %d", len(comparison.Comparisons))
	}

	group := comparison.Comparisons[0]

	if group.InputSize != 100000 {
		t.Errorf("expected input size 100000, got %d", group.InputSize)
	}

	if group.Fastest != "QuickSort" {
		t.Errorf("expected fastest algorithm QuickSort, got %s", group.Fastest)
	}

	if group.MostMemoryEfficient != "HeapSort" {
		t.Errorf("expected most memory-efficient algorithm HeapSort, got %s", group.MostMemoryEfficient)
	}

	var quickSortStats *services.AlgorithmStatistics

	for i := range group.Algorithms {
		if group.Algorithms[i].Algorithm == "QuickSort" {
			quickSortStats = &group.Algorithms[i]
			break
		}
	}

	if quickSortStats == nil {
		t.Fatal("QuickSort statistics not found")
	}

	if quickSortStats.Measurements != 2 {
		t.Errorf("expected 2 QuickSort measurements, got %d", quickSortStats.Measurements)
	}

	if quickSortStats.AvgExecutionTimeMs != 12 {
		t.Errorf("expected average time 12, got %f", quickSortStats.AvgExecutionTimeMs)
	}

	if quickSortStats.AvgMemoryUsageMB != 5 {
		t.Errorf("expected average memory 5, got %f", quickSortStats.AvgMemoryUsageMB)
	}
}

func TestComparisonServiceExperimentNotFound(t *testing.T) {
	db := setupTestDB(t)

	repo := repository.NewExperimentRepository(db)
	comparisonService := services.NewComparisonService(repo)

	_, err := comparisonService.Compare(999)

	if err != services.ErrExperimentNotFound {
		t.Errorf("expected ErrExperimentNotFound, got %v", err)
	}
}

func TestResultServiceValidation(t *testing.T) {
	db := setupTestDB(t)

	repo := repository.NewExperimentRepository(db)
	experimentService := services.NewExperimentService(repo)
	resultService := services.NewResultService(repo)

	experiment, err := experimentService.Create("Test experiment", "")
	if err != nil {
		t.Fatalf("failed to create experiment: %v", err)
	}

	tests := []struct {
		name      string
		algorithm string
		inputSize int64
		time      float64
		memory    float64
		accuracy  float64
	}{
		{"empty algorithm", "", 100, 10, 5, 100},
		{"zero input size", "QuickSort", 0, 10, 5, 100},
		{"negative time", "QuickSort", 100, -1, 5, 100},
		{"negative memory", "QuickSort", 100, 10, -1, 100},
		{"accuracy above 100", "QuickSort", 100, 10, 5, 101},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := resultService.Create(
				experiment.ID,
				test.algorithm,
				test.inputSize,
				test.time,
				test.memory,
				test.accuracy,
			)

			if err == nil {
				t.Error("expected validation error, got nil")
			}
		})
	}
}
