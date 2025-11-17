package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
)

type URL struct {
	Scheme string
	Host   string
	Port   int
	Path   string
}

type Response struct {
	StatusCode int
	StatusText string
	Headers    map[string]string
	Body       []byte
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

func ParseResponse(rawResponse []byte) (*Response, error) {
	if len(rawResponse) == 0 {
		return nil, errors.New("empty response")
	}

	separator := []byte("\r\n\r\n")
	sepIndex := bytes.Index(rawResponse, separator)

	if sepIndex == -1 {
		return nil, errors.New("malformed response: missing header/body separator")
	}

	headersSection := rawResponse[:sepIndex]
	bodySection := rawResponse[sepIndex+4:]

	headerLines := bytes.Split(headersSection, []byte("\r\n"))
	if len(headerLines) == 0 {
		return nil, errors.New("malformed response: no status line")
	}

	statusLine := string(headerLines[0])
	statusParts := strings.SplitN(statusLine, " ", 3)

	if len(statusParts) < 2 {
		return nil, errors.New("malformed status line")
	}

	// Extract status code
	statusCode, err := strconv.Atoi(statusParts[1])
	if err != nil {
		return nil, errors.New("invalid status code")
	}

	statusText := ""
	if len(statusParts) >= 3 {
		statusText = statusParts[2]
	}

	// Step 4: Parse headers (skip the first line since that's the status line)
	headers := make(map[string]string)

	for i := 1; i < len(headerLines); i++ {
		line := string(headerLines[i])

		// Skip empty lines
		if line == "" {
			continue
		}

		// Split by the first colon only
		colonIndex := strings.Index(line, ":")
		if colonIndex == -1 {
			continue // Skip malformed headers
		}

		key := strings.TrimSpace(line[:colonIndex])
		value := strings.TrimSpace(line[colonIndex+1:])

		headers[key] = value
	}

	// Step 5: Return the parsed response
	return &Response{
		StatusCode: statusCode,
		StatusText: statusText,
		Headers:    headers,
		Body:       bodySection,
	}, nil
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

func SendRequest(method string, url *URL, body string, contentType string) ([]byte, error) {
	address := fmt.Sprintf("%s:%d", url.Host, url.Port)
	conn, err := net.DialTimeout("tcp", address, 5*time.Second)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	var requestStr string
	switch method {
	case "GET":
		requestStr = BuildGETRequest(url)
	case "POST":
		requestStr = BuildPOSTRequest(url, body, contentType)
	default:
		return nil, errors.New("unsupported method")
	}

	_, err = conn.Write([]byte(requestStr))
	if err != nil {
		return nil, err
	}

	var response []byte
	buffer := make([]byte, 4096)
	for {
		n, err := conn.Read(buffer)

		if n > 0 {
			response = append(response, buffer[:n]...)
		}

		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
	}

	return response, nil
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
		//response, err := SendRequest("GET", parsed, "", "")
		println("URL:", rawURL)
		println("  Scheme:", parsed.Scheme)
		println("  Host:", parsed.Host)
		println("  Port:", parsed.Port)
		println("  Path:", parsed.Path)
		println()
	}

}
