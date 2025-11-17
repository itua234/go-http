package main

import (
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
