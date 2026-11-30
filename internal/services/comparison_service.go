package services

import (
	"errors"
	"sort"

	"github.com/ko4garM/CW_DEVOPS/internal/repository"
	"gorm.io/gorm"
)

type AlgorithmStatistics struct {
	Algorithm          string  `json:"algorithm"`
	Measurements       int     `json:"measurements"`
	AvgExecutionTimeMs float64 `json:"avg_execution_time_ms"`
	AvgMemoryUsageMB   float64 `json:"avg_memory_usage_mb"`
	AvgAccuracy        float64 `json:"avg_accuracy"`
}

type ComparisonGroup struct {
	InputSize           int64                 `json:"input_size"`
	Algorithms          []AlgorithmStatistics `json:"algorithms"`
	Fastest             string                `json:"fastest"`
	MostMemoryEfficient string                `json:"most_memory_efficient"`
	HighestAccuracy     string                `json:"highest_accuracy"`
}

type ComparisonResponse struct {
	ExperimentID uint              `json:"experiment_id"`
	Comparisons  []ComparisonGroup `json:"comparisons"`
}

type ComparisonService struct {
	repo *repository.ExperimentRepository
}

func NewComparisonService(repo *repository.ExperimentRepository) *ComparisonService {
	return &ComparisonService{repo: repo}
}

func (s *ComparisonService) Compare(experimentID uint) (*ComparisonResponse, error) {
	_, err := s.repo.FindByID(experimentID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrExperimentNotFound
	}
	if err != nil {
		return nil, err
	}

	results, err := s.repo.FindResults(experimentID)
	if err != nil {
		return nil, err
	}

	// Группируем результаты по размеру входных данных и алгоритму.
	type accumulator struct {
		count         int
		totalTime     float64
		totalMemory   float64
		totalAccuracy float64
	}

	groups := make(map[int64]map[string]*accumulator)

	for _, result := range results {
		if groups[result.InputSize] == nil {
			groups[result.InputSize] = make(map[string]*accumulator)
		}

		if groups[result.InputSize][result.Algorithm] == nil {
			groups[result.InputSize][result.Algorithm] = &accumulator{}
		}

		stats := groups[result.InputSize][result.Algorithm]
		stats.count++
		stats.totalTime += result.ExecutionTimeMs
		stats.totalMemory += result.MemoryUsageMB
		stats.totalAccuracy += result.Accuracy
	}

	response := &ComparisonResponse{
		ExperimentID: experimentID,
		Comparisons:  make([]ComparisonGroup, 0, len(groups)),
	}

	// Сортируем размеры входных данных для стабильного ответа API.
	inputSizes := make([]int64, 0, len(groups))
	for inputSize := range groups {
		inputSizes = append(inputSizes, inputSize)
	}
	sort.Slice(inputSizes, func(i, j int) bool {
		return inputSizes[i] < inputSizes[j]
	})

	for _, inputSize := range inputSizes {
		group := ComparisonGroup{
			InputSize:  inputSize,
			Algorithms: make([]AlgorithmStatistics, 0),
		}

		// Сортируем алгоритмы по названию.
		algorithmNames := make([]string, 0, len(groups[inputSize]))
		for name := range groups[inputSize] {
			algorithmNames = append(algorithmNames, name)
		}
		sort.Strings(algorithmNames)

		for _, name := range algorithmNames {
			stats := groups[inputSize][name]

			group.Algorithms = append(group.Algorithms, AlgorithmStatistics{
				Algorithm:          name,
				Measurements:       stats.count,
				AvgExecutionTimeMs: stats.totalTime / float64(stats.count),
				AvgMemoryUsageMB:   stats.totalMemory / float64(stats.count),
				AvgAccuracy:        stats.totalAccuracy / float64(stats.count),
			})
		}

		// Определяем победителей по каждому показателю.
		if len(group.Algorithms) > 0 {
			fastest := group.Algorithms[0]
			mostMemoryEfficient := group.Algorithms[0]
			highestAccuracy := group.Algorithms[0]

			for _, algorithm := range group.Algorithms[1:] {
				if algorithm.AvgExecutionTimeMs < fastest.AvgExecutionTimeMs {
					fastest = algorithm
				}
				if algorithm.AvgMemoryUsageMB < mostMemoryEfficient.AvgMemoryUsageMB {
					mostMemoryEfficient = algorithm
				}
				if algorithm.AvgAccuracy > highestAccuracy.AvgAccuracy {
					highestAccuracy = algorithm
				}
			}

			group.Fastest = fastest.Algorithm
			group.MostMemoryEfficient = mostMemoryEfficient.Algorithm
			group.HighestAccuracy = highestAccuracy.Algorithm
		}

		response.Comparisons = append(response.Comparisons, group)
	}

	return response, nil
}
