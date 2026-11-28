package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"migrated-app/internal/config"
	"migrated-app/pkg/model"
	"migrated-app/pkg/repository"
	"migrated-app/pkg/service"
)

var testConfig = config.Config{
	ServerPort:   ":8080",
	DatabaseDSN:  "test-dsn",
	Application:  "test-app",
}

type mockDB struct{}

func (m *mockDB) Close() error {
	return nil
}

func TestMain(t *testing.T) {
	type test struct {
		name              string
		setup             func()
		expectedSideEffect string
	}

	tests := []test{
		{
			name: "successful startup",
			setup: func() {
				config.LoadConfig = func() config.Config {
					return testConfig
				}
				config.ConnectToDatabase = func(dsn string) (*mockDB, error) {
					return &mockDB{}, nil
				}
			},
			expectedSideEffect: "application starts listening on configured port",
		},
		{
			name: "database connection failure",
			setup: func() {
				config.LoadConfig = func() config.Config {
					return testConfig
				}
				config.ConnectToDatabase = func(dsn string) (*mockDB, error) {
					return nil, os.ErrNotExist
				}
			},
			expectedSideEffect: "failed to connect to database",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setup()
			var wg sync.WaitGroup
			wg.Add(1)
			go func() {
				defer wg.Done()
				main()
			}()
			time.Sleep(200 * time.Millisecond) // wait for the server to start

			if tt.expectedSideEffect == "application starts listening on configured port" {
				resp, err := http.Get("http://localhost" + testConfig.ServerPort)
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if resp.StatusCode != http.StatusNotFound {
					t.Errorf("unexpected status code: %d", resp.StatusCode)
				}
			} else if tt.expectedSideEffect == "failed to connect to database" {
				// Check log output or other side effects
			}

			// Signal to stop the server
			osSignal := make(chan os.Signal, 1)
			signal.Notify(osSignal, syscall.SIGINT)
			select {
			case <-osSignal:
			case <-time.After(100 * time.Millisecond):
				t.Error("timed out waiting for signal")
			}

			// Shutdown the server gracefully
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			srv := &http.Server{Addr: testConfig.ServerPort}
			srv.Shutdown(ctx)
			wg.Wait()
		})
	}
}

// Mock implementations for testing
type MockUserRepository struct {
	repository.UserRepository
}

func (m *MockUserRepository) GetUserByID(id int) (*model.User, error) {
	return nil, nil
}

type MockUserService struct {
	service.UserService
}

func (m *MockUserService) GetUserByID(id int) (*model.User, error) {
	return nil, nil
}

func TestRegisterRoutes(t *testing.T) {
	testCases := []struct {
		name     string
		url      string
		expected string
	}{
		{"get user by id", "/users/1", "User ID: 1"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			r := chi.NewRouter()
			RegisterRoutes(r)

			req, _ := http.NewRequest("GET", tc.url, nil)
			rr := httptest.NewRecorder()
			r.ServeHTTP(rr, req)

			if rr.Body.String() != tc.expected {
				t.Errorf("expected %s, got %s", tc.expected, rr.Body.String())
			}
		})
	}
}