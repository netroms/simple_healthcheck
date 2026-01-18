package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const version = "1.0.0"

func main() {
	url, timeout, expectedStatus, jsonField, jsonValue, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := doHealthCheck(url, timeout, expectedStatus, jsonField, jsonValue); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	os.Exit(0)
}

// parseArgs parses command line arguments and returns configuration
func parseArgs(args []string) (url string, timeout time.Duration, expectedStatus int, jsonField string, jsonValue string, err error) {
	fs := flag.NewFlagSet("healthcheck", flag.ContinueOnError)

	// Custom usage message
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: healthcheck [options] <url>\n\n")
		fmt.Fprintf(os.Stderr, "A minimal health check utility for Docker containers.\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		fs.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  healthcheck http://localhost:8080/health\n")
		fmt.Fprintf(os.Stderr, "  healthcheck -timeout=2s http://localhost:8080/health\n")
		fmt.Fprintf(os.Stderr, "  healthcheck -status=201 http://localhost:8080/ready\n")
		fmt.Fprintf(os.Stderr, "  healthcheck -json-field=status -json-value=ok http://localhost:8080/health\n")
		fmt.Fprintf(os.Stderr, "  healthcheck -json-field=data.ready -json-value=true http://localhost:8080/health\n")
	}

	timeoutFlag := fs.Duration("timeout", 5*time.Second, "Request timeout (e.g., 5s, 500ms)")
	statusFlag := fs.Int("status", 200, "Expected HTTP status code (0 = accept any 2xx)")
	jsonFieldFlag := fs.String("json-field", "", "JSON field to check (dot notation: status or data.health)")
	jsonValueFlag := fs.String("json-value", "", "Expected value for the JSON field")
	versionFlag := fs.Bool("version", false, "Print version and exit")

	if err := fs.Parse(args); err != nil {
		return "", 0, 0, "", "", err
	}

	if *versionFlag {
		fmt.Printf("healthcheck version %s\n", version)
		os.Exit(0)
	}

	// URL is required as positional argument
	if fs.NArg() < 1 {
		fs.Usage()
		return "", 0, 0, "", "", errors.New("missing required URL argument")
	}

	url = fs.Arg(0)

	// Validate URL has scheme
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return "", 0, 0, "", "", fmt.Errorf("URL must start with http:// or https://: %s", url)
	}

	// Validate json-field and json-value are used together
	if (*jsonFieldFlag != "" && *jsonValueFlag == "") || (*jsonFieldFlag == "" && *jsonValueFlag != "") {
		return "", 0, 0, "", "", errors.New("-json-field and -json-value must be used together")
	}

	return url, *timeoutFlag, *statusFlag, *jsonFieldFlag, *jsonValueFlag, nil
}

// doHealthCheck performs the HTTP health check and returns an error if it fails
func doHealthCheck(url string, timeout time.Duration, expectedStatus int, jsonField string, jsonValue string) error {
	// Create HTTP client with timeout and no redirect following
	client := &http.Client{
		Timeout: timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	// Make the request
	resp, err := client.Get(url)
	if err != nil {
		// Provide user-friendly error messages
		if os.IsTimeout(err) || strings.Contains(err.Error(), "timeout") || strings.Contains(err.Error(), "deadline exceeded") {
			return fmt.Errorf("timeout after %s", timeout)
		}
		if strings.Contains(err.Error(), "connection refused") {
			return fmt.Errorf("connection refused to %s", url)
		}
		return fmt.Errorf("request failed: %v", err)
	}
	defer resp.Body.Close()

	// Validate status code
	if !isStatusValid(resp.StatusCode, expectedStatus) {
		if expectedStatus == 0 {
			return fmt.Errorf("expected status 2xx, got %d", resp.StatusCode)
		}
		return fmt.Errorf("expected status %d, got %d", expectedStatus, resp.StatusCode)
	}

	// If no JSON validation required, we're done
	if jsonField == "" {
		return nil
	}

	// Read response body for JSON validation
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %v", err)
	}

	// Parse JSON
	var data map[string]any
	if err := json.Unmarshal(body, &data); err != nil {
		return fmt.Errorf("failed to parse JSON response: %v", err)
	}

	// Get the field value
	actualValue, found := getJSONField(data, jsonField)
	if !found {
		return fmt.Errorf("field '%s' not found in response", jsonField)
	}

	// Compare values
	if actualValue != jsonValue {
		return fmt.Errorf("field '%s' expected '%s', got '%s'", jsonField, jsonValue, actualValue)
	}

	return nil
}

// isStatusValid checks if the actual status code matches the expected status
// If expectedStatus is 0, any 2xx status is accepted
func isStatusValid(actual, expected int) bool {
	if expected == 0 {
		return actual >= 200 && actual < 300
	}
	return actual == expected
}

// getJSONField retrieves a field value from a JSON map using dot notation
// Returns the value as a string and a boolean indicating if the field was found
func getJSONField(data map[string]any, field string) (string, bool) {
	parts := strings.Split(field, ".")

	var current any = data
	for _, part := range parts {
		// Current must be a map to continue traversal
		m, ok := current.(map[string]any)
		if !ok {
			return "", false
		}

		val, exists := m[part]
		if !exists {
			return "", false
		}
		current = val
	}

	// Convert the final value to string
	return fmt.Sprintf("%v", current), true
}
