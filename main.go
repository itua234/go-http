package main

import (
	"errors"
	"strconv"
	"strings"
)

type URL struct {
	Scheme string
	Host   string
	Port   int
	Path   string
}

func ParseURL(rawURL string) (*URL, error) {
	if rawURL == "" {
		return nil, errors.New("empty URL")
	}

	result := &URL{}
	remaining := rawURL

	schemeEnd := strings.Index(remaining, "://")
	if schemeEnd == -1 {
		return nil, errors.New("invalid URL: missing scheme (http:// or https://)")
	}

	result.Scheme = remaining[:schemeEnd]
	if result.Scheme != "http" && result.Scheme != "https" {
		return nil, errors.New("unsupported scheme: only http and https are supported")
	}

	remaining = remaining[schemeEnd+3:]

	hostEnd := len(remaining)
	if idx := strings.IndexAny(remaining, "/?#"); idx != -1 {
		hostEnd = idx
	}

	hostPart := remaining[:hostEnd]
	remaining = remaining[hostEnd:]

	if colonIdx := strings.Index(hostPart, ":"); colonIdx != -1 {
		result.Host = hostPart[:colonIdx]
		portStr := hostPart[colonIdx+1:]

		port, err := strconv.Atoi(portStr)
		if err != nil {
			return nil, errors.New("invalid port number")
		}
		result.Port = port
	} else {
		result.Host = hostPart
		if result.Scheme == "https" {
			result.Port = 443
		} else {
			result.Port = 80
		}
	}

	pathEnd := len(remaining)
	if idx := strings.IndexAny(remaining, "?#"); idx != -1 {
		pathEnd = idx
	}
	result.Path = remaining[:pathEnd]
	if result.Path == "" {
		result.Path = "/"
	}

	return result, nil
}

func main() {
	urls := []string{
		"http://example.com/path",
		"https://api.example.com:8080/users",
		"http://localhost:3000/",
		"https://example.com",
	}

	for _, rawURL := range urls {
		parsed, err := ParseURL(rawURL)
		if err != nil {
			println("Error:", err.Error())
			continue
		}
		println("URL:", rawURL)
		println("  Scheme:", parsed.Scheme)
		println("  Host:", parsed.Host)
		println("  Port:", parsed.Port)
		println("  Path:", parsed.Path)
		println()
	}
}
