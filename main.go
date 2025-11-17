package main

import (
	"errors"
	"fmt"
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

func BuildGETRequest(url *URL) string {
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("GET %s HTTP/1.1\r\n", url.Path))
	builder.WriteString(fmt.Sprintf("Host: %s\r\n", url.Host))
	builder.WriteString("User-Agent: Go-Minimal-HTTP-Client/1.0\r\n")
	builder.WriteString("Connection: close\r\n")
	builder.WriteString("\r\n")
	return builder.String()
}

func BuildPOSTRequest(url *URL, body string, contentType string) string {
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("POST %s HTTP/1.1\r\n", url.Path))
	builder.WriteString(fmt.Sprintf("Host: %s\r\n", url.Host))
	builder.WriteString(fmt.Sprintf("Content-Type: %s\r\n", contentType))
	builder.WriteString("User-Agent: Go-Minimal-HTTP-Client/1.0\r\n")
	builder.WriteString("Connection: close\r\n")
	builder.WriteString(fmt.Sprintf("Content-Length: %d\r\n", len(body)))
	builder.WriteString("\r\n")
	builder.WriteString(body)
	return builder.String()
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

	request := ""
	request += "GET /path HTTP/1.1\r\n"
	request += "Host: example.com\r\n"
	request += "Connection: close\r\n"
	request += "\r\n"
}
