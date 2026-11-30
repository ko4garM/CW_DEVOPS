package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/ko4garM/CW_DEVOPS/internal/database"
	"github.com/ko4garM/CW_DEVOPS/internal/handlers"
	"github.com/ko4garM/CW_DEVOPS/internal/repository"
	"github.com/ko4garM/CW_DEVOPS/internal/services"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type testServer struct {
	router *gin.Engine
}

func setupTestServer(t *testing.T) *testServer {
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
		t.Fatalf("failed to migrate database: %v", err)
	}

	repo := repository.NewExperimentRepository(db)

	experimentService := services.NewExperimentService(repo)
	resultService := services.NewResultService(repo)
	comparisonService := services.NewComparisonService(repo)

	experimentHandler := handlers.NewExperimentHandler(experimentService)
	resultHandler := handlers.NewResultHandler(resultService)
	comparisonHandler := handlers.NewComparisonHandler(comparisonService)

	gin.SetMode(gin.TestMode)
	router := gin.New()

	api := router.Group("/api/v1")
	{
		experiments := api.Group("/experiments")
		{
			experiments.POST("", experimentHandler.Create)
			experiments.GET("", experimentHandler.GetAll)
			experiments.GET("/:id", experimentHandler.GetByID)
			experiments.DELETE("/:id", experimentHandler.Delete)

			experiments.POST("/:id/results", resultHandler.Create)
			experiments.GET("/:id/results", resultHandler.GetAll)
			experiments.GET("/:id/compare", comparisonHandler.Compare)
		}
	}

	return &testServer{router: router}
}

func performRequest(router http.Handler, method, path, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	return response
}

func TestExperimentAPIFlow(t *testing.T) {
	server := setupTestServer(t)

	// 1. Создаём эксперимент.
	createResponse := performRequest(
		server.router,
		http.MethodPost,
		"/api/v1/experiments",
		`{"name":"Sorting test","description":"API integration test"}`,
	)

	if createResponse.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", createResponse.Code, createResponse.Body.String())
	}

	var experiment struct {
		ID uint `json:"id"`
	}

	if err := json.Unmarshal(createResponse.Body.Bytes(), &experiment); err != nil {
		t.Fatalf("failed to decode experiment: %v", err)
	}

	if experiment.ID == 0 {
		t.Fatal("expected experiment ID to be greater than zero")
	}

	// 2. Добавляем результат QuickSort.
	resultResponse := performRequest(
		server.router,
		http.MethodPost,
		"/api/v1/experiments/1/results",
		`{
			"algorithm":"QuickSort",
			"input_size":100000,
			"execution_time_ms":12.5,
			"memory_usage_mb":4.2,
			"accuracy":100
		}`,
	)

	if resultResponse.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", resultResponse.Code, resultResponse.Body.String())
	}

	// 3. Добавляем результат HeapSort.
	resultResponse = performRequest(
		server.router,
		http.MethodPost,
		"/api/v1/experiments/1/results",
		`{
			"algorithm":"HeapSort",
			"input_size":100000,
			"execution_time_ms":18.3,
			"memory_usage_mb":3.8,
			"accuracy":100
		}`,
	)

	if resultResponse.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", resultResponse.Code, resultResponse.Body.String())
	}

	// 4. Получаем список экспериментов.
	listResponse := performRequest(
		server.router,
		http.MethodGet,
		"/api/v1/experiments",
		"",
	)

	if listResponse.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", listResponse.Code)
	}

	// 5. Проверяем сравнение.
	comparisonResponse := performRequest(
		server.router,
		http.MethodGet,
		"/api/v1/experiments/1/compare",
		"",
	)

	if comparisonResponse.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", comparisonResponse.Code, comparisonResponse.Body.String())
	}

	var comparison struct {
		Comparisons []struct {
			Fastest string `json:"fastest"`
		} `json:"comparisons"`
	}

	if err := json.Unmarshal(comparisonResponse.Body.Bytes(), &comparison); err != nil {
		t.Fatalf("failed to decode comparison: %v", err)
	}

	if len(comparison.Comparisons) != 1 {
		t.Fatalf("expected 1 comparison group, got %d", len(comparison.Comparisons))
	}

	if comparison.Comparisons[0].Fastest != "QuickSort" {
		t.Errorf("expected QuickSort to be fastest, got %s", comparison.Comparisons[0].Fastest)
	}

	// 6. Проверяем несуществующий эксперимент.
	notFoundResponse := performRequest(
		server.router,
		http.MethodGet,
		"/api/v1/experiments/9999",
		"",
	)

	if notFoundResponse.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", notFoundResponse.Code)
	}
}

func TestCreateExperimentValidation(t *testing.T) {
	server := setupTestServer(t)

	response := performRequest(
		server.router,
		http.MethodPost,
		"/api/v1/experiments",
		`{"name":"A","description":"Invalid name"}`,
	)

	if response.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", response.Code)
	}
}
