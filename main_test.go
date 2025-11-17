package main

import (
	"net"
	"strings"
	"testing"
)

func TestParseURL(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expected    *URL
		expectError bool
	}{
		{
			name:  "simple HTTP URL",
			input: "http://example.com/path",
			expected: &URL{
				Scheme: "http",
				Host:   "example.com",
				Port:   80,
				Path:   "/path",
			},
			expectError: false,
		},
		{
			name:  "HTTPS with custom port",
			input: "https://api.example.com:8080/users",
			expected: &URL{
				Scheme: "https",
				Host:   "api.example.com",
				Port:   8080,
				Path:   "/users",
			},
			expectError: false,
		},
		{
			name:  "URL with no path",
			input: "http://example.com",
			expected: &URL{
				Scheme: "http",
				Host:   "example.com",
				Port:   80,
				Path:   "/",
			},
			expectError: false,
		},
		{
			name:  "URL with port but no path",
			input: "http://example.com:3000",
			expected: &URL{
				Scheme: "http",
				Host:   "example.com",
				Port:   3000,
				Path:   "/",
			},
			expectError: false,
		},
		{
			name:        "missing scheme",
			input:       "example.com/path",
			expected:    nil,
			expectError: true,
		},
		{
			name:        "empty URL",
			input:       "",
			expected:    nil,
			expectError: true,
		},
		{
			name:        "invalid port",
			input:       "http://example.com:abc/path",
			expected:    nil,
			expectError: true,
		},
	}

	// Run each test case
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseURL(tt.input)

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if result.Scheme != tt.expected.Scheme {
				t.Errorf("Scheme: got %v, want %v", result.Scheme, tt.expected.Scheme)
			}
			if result.Host != tt.expected.Host {
				t.Errorf("Host: got %v, want %v", result.Host, tt.expected.Host)
			}
			if result.Port != tt.expected.Port {
				t.Errorf("Port: got %v, want %v", result.Port, tt.expected.Port)
			}
			if result.Path != tt.expected.Path {
				t.Errorf("Path: got %v, want %v", result.Path, tt.expected.Path)
			}
		})
	}
}

func TestBuildGETRequest(t *testing.T) {
	url := &URL{
		Scheme: "http",
		Host:   "example.com",
		Port:   80,
		Path:   "/api/users",
	}

	request := BuildGETRequest(url)

	expectedParts := []string{
		"GET /api/users HTTP/1.1\r\n",
		"Host: example.com\r\n",
		"Connection: close\r\n",
		"\r\n",
	}
	for _, part := range expectedParts {
		if !strings.Contains(request, part) {
			t.Errorf("request missing expected part: %q", part)
		}
	}

	if !strings.HasSuffix(request, "\r\n") {
		t.Errorf("request should end with \\r\\n")
	}
}

func TestBuildPOSTRequest(t *testing.T) {
	url := &URL{
		Scheme: "http",
		Host:   "api.example.com",
		Port:   80,
		Path:   "/users",
	}

	body := `{"name":"John","age":30}`
	contentType := "application/json"
	request := BuildPOSTRequest(url, body, contentType)

	expectedParts := []string{
		"POST /users HTTP/1.1\r\n",
		"Host: api.example.com\r\n",
		"Content-Type: application/json\r\n",
		"Content-Length: 24\r\n",
		"Connection: close\r\n",
		"\r\n",
		`{"name":"John","age":30}`,
	}

	for _, part := range expectedParts {
		if !strings.Contains(request, part) {
			t.Errorf("request missing expected part: %q", part)
		}
	}

	if !strings.HasSuffix(request, body) {
		t.Errorf("request should end with body")
	}
}

func TestParseResponse(t *testing.T) {
	tests := []struct {
		name          string
		rawResponse   string
		expectedCode  int
		expectedText  string
		expectedBody  string
		expectedError bool
	}{
		{
			name: "simple 200 response",
			rawResponse: "HTTP/1.1 200 OK\r\n" +
				"Content-Type: application/json\r\n" +
				"Content-Length: 27\r\n" +
				"\r\n" +
				`{"message":"Hello, World!"}`,
			expectedCode:  200,
			expectedText:  "OK",
			expectedBody:  `{"message":"Hello, World!"}`,
			expectedError: false,
		},
		{
			name: "404 response",
			rawResponse: "HTTP/1.1 404 Not Found\r\n" +
				"Content-Type: text/plain\r\n" +
				"\r\n" +
				"Page not found",
			expectedCode:  404,
			expectedText:  "Not Found",
			expectedBody:  "Page not found",
			expectedError: false,
		},
		{
			name: "response with no body",
			rawResponse: "HTTP/1.1 204 No Content\r\n" +
				"Date: Mon, 17 Nov 2025 10:30:00 GMT\r\n" +
				"\r\n",
			expectedCode:  204,
			expectedText:  "No Content",
			expectedBody:  "",
			expectedError: false,
		},
		{
			name:          "malformed response - no separator",
			rawResponse:   "HTTP/1.1 200 OK\r\nContent-Type: text/plain",
			expectedError: true,
		},
		{
			name:          "empty response",
			rawResponse:   "",
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response, err := ParseResponse([]byte(tt.rawResponse))

			if tt.expectedError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if response.StatusCode != tt.expectedCode {
				t.Errorf("StatusCode: got %v, want %v", response.StatusCode, tt.expectedCode)
			}

			if response.StatusText != tt.expectedText {
				t.Errorf("StatusText: got %v, want %v", response.StatusText, tt.expectedText)
			}

			if string(response.Body) != tt.expectedBody {
				t.Errorf("Body: got %v, want %v", string(response.Body), tt.expectedBody)
			}

			if tt.expectedCode == 200 {
				if _, exists := response.Headers["Content-Type"]; !exists {
					t.Errorf("expected Content-Type header to exist")
				}
			}
		})
	}
}

func TestSendRequestWithMockServer(t *testing.T) {
	// Create a mock TCP server
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to create listener: %v", err)
	}
	defer listener.Close()

	// Get the actual port assigned
	addr := listener.Addr().(*net.TCPAddr)

	// Server goroutine
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		// Read the request (we don't validate it here)
		buffer := make([]byte, 1024)
		conn.Read(buffer)

		// Send a mock response
		response := "HTTP/1.1 200 OK\r\n" +
			"Content-Type: text/plain\r\n" +
			"Content-Length: 5\r\n" +
			"\r\n" +
			"Hello"
		conn.Write([]byte(response))
	}()

	// Make request to our mock server
	url := &URL{
		Scheme: "http",
		Host:   "127.0.0.1",
		Port:   addr.Port,
		Path:   "/test",
	}

	rawResponse, err := SendRequest("GET", url, "", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify response
	response, err := ParseResponse(rawResponse)
	if err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if response.StatusCode != 200 {
		t.Errorf("expected status 200, got %d", response.StatusCode)
	}

	if string(response.Body) != "Hello" {
		t.Errorf("expected body 'Hello', got %q", string(response.Body))
	}
}
