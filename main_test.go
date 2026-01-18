package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

// Test JSON field traversal with dot notation
func TestGetJSONField(t *testing.T) {
	tests := []struct {
		name      string
		jsonData  string
		field     string
		wantValue string
		wantFound bool
	}{
		{
			name:      "simple field",
			jsonData:  `{"status": "ok"}`,
			field:     "status",
			wantValue: "ok",
			wantFound: true,
		},
		{
			name:      "nested field",
			jsonData:  `{"data": {"health": "good"}}`,
			field:     "data.health",
			wantValue: "good",
			wantFound: true,
		},
		{
			name:      "deeply nested field",
			jsonData:  `{"level1": {"level2": {"level3": "value"}}}`,
			field:     "level1.level2.level3",
			wantValue: "value",
			wantFound: true,
		},
		{
			name:      "boolean true as string",
			jsonData:  `{"ready": true}`,
			field:     "ready",
			wantValue: "true",
			wantFound: true,
		},
		{
			name:      "boolean false as string",
			jsonData:  `{"ready": false}`,
			field:     "ready",
			wantValue: "false",
			wantFound: true,
		},
		{
			name:      "number as string",
			jsonData:  `{"count": 42}`,
			field:     "count",
			wantValue: "42",
			wantFound: true,
		},
		{
			name:      "missing field",
			jsonData:  `{"status": "ok"}`,
			field:     "health",
			wantValue: "",
			wantFound: false,
		},
		{
			name:      "missing nested field",
			jsonData:  `{"data": {"status": "ok"}}`,
			field:     "data.health",
			wantValue: "",
			wantFound: false,
		},
		{
			name:      "field in non-object",
			jsonData:  `{"data": "string"}`,
			field:     "data.health",
			wantValue: "",
			wantFound: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var data map[string]any
			if err := json.Unmarshal([]byte(tt.jsonData), &data); err != nil {
				t.Fatalf("failed to unmarshal test JSON: %v", err)
			}

			gotValue, gotFound := getJSONField(data, tt.field)
			if gotFound != tt.wantFound {
				t.Errorf("getJSONField() found = %v, want %v", gotFound, tt.wantFound)
			}
			if gotValue != tt.wantValue {
				t.Errorf("getJSONField() value = %q, want %q", gotValue, tt.wantValue)
			}
		})
	}
}

// Test status code validation
func TestIsStatusValid(t *testing.T) {
	tests := []struct {
		name           string
		actualStatus   int
		expectedStatus int
		want           bool
	}{
		{
			name:           "exact match 200",
			actualStatus:   200,
			expectedStatus: 200,
			want:           true,
		},
		{
			name:           "exact match 201",
			actualStatus:   201,
			expectedStatus: 201,
			want:           true,
		},
		{
			name:           "exact mismatch",
			actualStatus:   500,
			expectedStatus: 200,
			want:           false,
		},
		{
			name:           "any 2xx - 200",
			actualStatus:   200,
			expectedStatus: 0,
			want:           true,
		},
		{
			name:           "any 2xx - 201",
			actualStatus:   201,
			expectedStatus: 0,
			want:           true,
		},
		{
			name:           "any 2xx - 204",
			actualStatus:   204,
			expectedStatus: 0,
			want:           true,
		},
		{
			name:           "any 2xx - 299",
			actualStatus:   299,
			expectedStatus: 0,
			want:           true,
		},
		{
			name:           "any 2xx - 300 fails",
			actualStatus:   300,
			expectedStatus: 0,
			want:           false,
		},
		{
			name:           "any 2xx - 199 fails",
			actualStatus:   199,
			expectedStatus: 0,
			want:           false,
		},
		{
			name:           "any 2xx - 500 fails",
			actualStatus:   500,
			expectedStatus: 0,
			want:           false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isStatusValid(tt.actualStatus, tt.expectedStatus)
			if got != tt.want {
				t.Errorf("isStatusValid(%d, %d) = %v, want %v",
					tt.actualStatus, tt.expectedStatus, got, tt.want)
			}
		})
	}
}

// Integration tests with mock HTTP server
func TestHealthCheck(t *testing.T) {
	tests := []struct {
		name           string
		handler        http.HandlerFunc
		timeout        time.Duration
		expectedStatus int
		jsonField      string
		jsonValue      string
		wantErr        bool
		errContains    string
	}{
		{
			name: "successful simple check",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			},
			timeout:        5 * time.Second,
			expectedStatus: 200,
			wantErr:        false,
		},
		{
			name: "wrong status code",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusServiceUnavailable)
			},
			timeout:        5 * time.Second,
			expectedStatus: 200,
			wantErr:        true,
			errContains:    "expected status 200, got 503",
		},
		{
			name: "accept any 2xx - 201",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusCreated)
			},
			timeout:        5 * time.Second,
			expectedStatus: 0,
			wantErr:        false,
		},
		{
			name: "accept any 2xx - 500 fails",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
			},
			timeout:        5 * time.Second,
			expectedStatus: 0,
			wantErr:        true,
			errContains:    "expected status 2xx, got 500",
		},
		{
			name: "JSON field validation success",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				fmt.Fprint(w, `{"status": "ok"}`)
			},
			timeout:        5 * time.Second,
			expectedStatus: 200,
			jsonField:      "status",
			jsonValue:      "ok",
			wantErr:        false,
		},
		{
			name: "JSON field validation - wrong value",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				fmt.Fprint(w, `{"status": "error"}`)
			},
			timeout:        5 * time.Second,
			expectedStatus: 200,
			jsonField:      "status",
			jsonValue:      "ok",
			wantErr:        true,
			errContains:    "field 'status' expected 'ok', got 'error'",
		},
		{
			name: "JSON field validation - missing field",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				fmt.Fprint(w, `{"health": "ok"}`)
			},
			timeout:        5 * time.Second,
			expectedStatus: 200,
			jsonField:      "status",
			jsonValue:      "ok",
			wantErr:        true,
			errContains:    "field 'status' not found",
		},
		{
			name: "JSON nested field validation",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				fmt.Fprint(w, `{"data": {"ready": "true"}}`)
			},
			timeout:        5 * time.Second,
			expectedStatus: 200,
			jsonField:      "data.ready",
			jsonValue:      "true",
			wantErr:        false,
		},
		{
			name: "JSON boolean field as string",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				fmt.Fprint(w, `{"ready": true}`)
			},
			timeout:        5 * time.Second,
			expectedStatus: 200,
			jsonField:      "ready",
			jsonValue:      "true",
			wantErr:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(tt.handler)
			defer server.Close()

			err := doHealthCheck(server.URL, tt.timeout, tt.expectedStatus, tt.jsonField, tt.jsonValue)

			if tt.wantErr {
				if err == nil {
					t.Errorf("doHealthCheck() expected error, got nil")
					return
				}
				if tt.errContains != "" && !contains(err.Error(), tt.errContains) {
					t.Errorf("doHealthCheck() error = %q, want error containing %q", err.Error(), tt.errContains)
				}
			} else {
				if err != nil {
					t.Errorf("doHealthCheck() unexpected error: %v", err)
				}
			}
		})
	}
}

// Test timeout behavior
func TestHealthCheckTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	err := doHealthCheck(server.URL, 10*time.Millisecond, 200, "", "")
	if err == nil {
		t.Error("expected timeout error, got nil")
	}
}

// Test connection refused
func TestHealthCheckConnectionRefused(t *testing.T) {
	// Use a port that's unlikely to be in use
	err := doHealthCheck("http://127.0.0.1:59999", 1*time.Second, 200, "", "")
	if err == nil {
		t.Error("expected connection error, got nil")
	}
}

// Helper function for string contains check
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && searchString(s, substr)))
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// Test main function behavior via exit code
func TestMainUsage(t *testing.T) {
	// Save original args and restore after test
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	// Test with no arguments - should print usage
	os.Args = []string{"healthcheck"}

	// We can't easily test os.Exit, but we can test the parseArgs function
	_, _, _, _, _, err := parseArgs([]string{})
	if err == nil {
		t.Error("parseArgs with no URL should return error")
	}
}
