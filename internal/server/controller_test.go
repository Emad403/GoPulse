package server

import (
	"bytes"
	"encoding/json"
	"golang-load-tester/internal"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// MockLoadTestEngine implements the LoadTestEngine interface for testing
type MockLoadTestEngine struct {
	running bool
	metrics internal.Metrics
}

func (m *MockLoadTestEngine) StartTest(config internal.TestConfig, requestFunc internal.RequestFunction) error {
	m.running = true
	return nil
}

func (m *MockLoadTestEngine) StopTest() error {
	m.running = false
	return nil
}

func (m *MockLoadTestEngine) GetMetrics() internal.Metrics {
	return m.metrics
}

func (m *MockLoadTestEngine) IsRunning() bool {
	return m.running
}

func TestController_StartTest(t *testing.T) {
	engine := &MockLoadTestEngine{}
	controller := NewController(engine)

	config := internal.TestConfig{
		Duration:          60 * time.Second,
		RequestsPerSecond: 10,
		TargetURL:         "http://example.com",
		MetricInterval:    time.Second,
	}

	err := controller.StartTest(config)
	if err != nil {
		t.Fatalf("StartTest failed: %v", err)
	}

	if !engine.IsRunning() {
		t.Error("Engine should be running after StartTest")
	}
}

func TestController_StartTest_AlreadyRunning(t *testing.T) {
	engine := &MockLoadTestEngine{running: true}
	controller := NewController(engine)

	config := internal.TestConfig{
		Duration:          60 * time.Second,
		RequestsPerSecond: 10,
		TargetURL:         "http://example.com",
		MetricInterval:    time.Second,
	}

	err := controller.StartTest(config)
	if err == nil {
		t.Error("StartTest should fail when engine is already running")
	}
}

func TestController_StopTest(t *testing.T) {
	engine := &MockLoadTestEngine{running: true}
	controller := NewController(engine)

	// Start a test first
	config := internal.TestConfig{
		Duration:          60 * time.Second,
		RequestsPerSecond: 10,
		TargetURL:         "http://example.com",
		MetricInterval:    time.Second,
	}
	controller.StartTest(config)

	err := controller.StopTest()
	if err != nil {
		t.Fatalf("StopTest failed: %v", err)
	}

	if engine.IsRunning() {
		t.Error("Engine should not be running after StopTest")
	}
}

func TestController_GetStatus(t *testing.T) {
	engine := &MockLoadTestEngine{}
	controller := NewController(engine)

	// Test when no test is running
	status := controller.GetStatus()
	if status.IsRunning {
		t.Error("Status should show not running when no test is active")
	}

	// Start a test
	config := internal.TestConfig{
		Duration:          60 * time.Second,
		RequestsPerSecond: 10,
		TargetURL:         "http://example.com",
		MetricInterval:    time.Second,
	}
	controller.StartTest(config)

	status = controller.GetStatus()
	if !status.IsRunning {
		t.Error("Status should show running when test is active")
	}
}

func TestAPIEndpoints(t *testing.T) {
	engine := &MockLoadTestEngine{}
	controller := NewController(engine)
	server := NewServerWithController(controller)
	server.RegisterRoutes()

	t.Run("StartTest API", func(t *testing.T) {
		config := internal.TestConfig{
			Duration:          60 * time.Second,
			RequestsPerSecond: 10,
			TargetURL:         "http://example.com",
			MetricInterval:    time.Second,
		}

		body, _ := json.Marshal(config)
		req, _ := http.NewRequest("POST", "/api/test/start", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		server.router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("Start test returned wrong status code: got %v want %v", status, http.StatusOK)
		}
	})

	t.Run("GetStatus API", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/test/status", nil)
		rr := httptest.NewRecorder()
		server.router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("Get status returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var response internal.TestStatus
		err := json.Unmarshal(rr.Body.Bytes(), &response)
		if err != nil {
			t.Errorf("Failed to unmarshal status response: %v", err)
		}
	})

	t.Run("StopTest API", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/api/test/stop", nil)
		rr := httptest.NewRecorder()
		server.router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("Stop test returned wrong status code: got %v want %v", status, http.StatusOK)
		}
	})

	t.Run("GetResults API", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/test/results", nil)
		rr := httptest.NewRecorder()
		server.router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("Get results returned wrong status code: got %v want %v", status, http.StatusOK)
		}
	})
}

func TestValidateConfig(t *testing.T) {
	controller := &Controller{}

	tests := []struct {
		name    string
		config  internal.TestConfig
		wantErr bool
	}{
		{
			name: "valid config",
			config: internal.TestConfig{
				Duration:          60 * time.Second,
				RequestsPerSecond: 10,
				TargetURL:         "http://example.com",
			},
			wantErr: false,
		},
		{
			name: "invalid duration",
			config: internal.TestConfig{
				Duration:          0,
				RequestsPerSecond: 10,
				TargetURL:         "http://example.com",
			},
			wantErr: true,
		},
		{
			name: "invalid RPS",
			config: internal.TestConfig{
				Duration:          60 * time.Second,
				RequestsPerSecond: 0,
				TargetURL:         "http://example.com",
			},
			wantErr: true,
		},
		{
			name: "missing URL",
			config: internal.TestConfig{
				Duration:          60 * time.Second,
				RequestsPerSecond: 10,
				TargetURL:         "",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := controller.validateConfig(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateConfig() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
