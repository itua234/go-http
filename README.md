# Minimal HTTP Client in Go

A from-scratch implementation of an HTTP/HTTPS client in Go that demonstrates how HTTP works at the TCP socket level, without using any high-level HTTP libraries.

## 🎯 Project Overview

This project implements a minimal but functional HTTP client that can:
- Send GET and POST requests
- Parse URLs manually
- Build HTTP request strings from scratch
- Communicate over raw TCP sockets
- Parse HTTP responses (status codes, headers, body)

**Built without:** `net/http`, `http.Client`, or any other high-level HTTP libraries.

**Built with:** Only `net` (for TCP sockets), `crypto/tls` (for HTTPS), and standard string manipulation.

## Motivation

Most developers use HTTP clients without understanding what happens under the hood. This project answers questions like:
- What actually gets sent over the network when you make an HTTP request?
- How does the client know where headers end and the body begins?
- What's the difference between HTTP and HTTPS at the socket level?
- How do you parse a URL into its components?

By building an HTTP client from scratch, you gain deep insight into:
- The HTTP protocol structure
- TCP socket programming
- Request/response parsing
- Network programming fundamentals

## Architecture

The client is built in layers:
```
┌─────────────────────────────────┐
│   High-Level API (GET/POST)     │
├─────────────────────────────────┤
│   Request Builder               │
│   (Format HTTP strings)         │
├─────────────────────────────────┤
│   Socket Layer                  │
│   (TCP/TLS connections)         │
├─────────────────────────────────┤
│   Response Parser               │
│   (Parse HTTP responses)        │
├─────────────────────────────────┤
│   URL Parser                    │
│   (Extract host, port, path)    │
└─────────────────────────────────┘
```

### Core Components

1. **URL Parser** (`ParseURL`)
   - Manually parses URLs into scheme, host, port, and path
   - Handles default ports (80 for HTTP, 443 for HTTPS)

2. **Request Builders** (`BuildGETRequest`, `BuildPOSTRequest`)
   - Formats HTTP request strings with proper `\r\n` line endings
   - Adds required headers (Host, Content-Length, etc.)

3. **Socket Communication** (`SendRequest`)
   - Opens TCP connections for HTTP
   - Uses TLS for HTTPS encryption
   - Reads response data in chunks

4. **Response Parser** (`ParseResponse`)
   - Extracts status code, status text, headers, and body
   - Handles various response formats

## Installation
```bash
git clone https://github.com/yourusername/go-http-client.git
cd go-http-client
go run main.go
```

Or use it as a library:
```bash
go get github.com/yourusername/go-http-client
```

## Usage

### Basic GET Request
```go
package main

import (
    "fmt"
    client "github.com/yourusername/go-http-client"
)

func main() {
    response, err := client.GET("http://httpbin.org/get")
    if err != nil {
        fmt.Printf("Error: %v\n", err)
        return
    }
    
    fmt.Printf("Status: %d %s\n", response.StatusCode, response.StatusText)
    fmt.Printf("Body: %s\n", string(response.Body))
}
```

### POST Request with JSON
```go
jsonBody := `{"name":"John Doe","email":"john@example.com"}`

response, err := client.POST(
    "https://httpbin.org/post",
    jsonBody,
    "application/json",
)

if err != nil {
    fmt.Printf("Error: %v\n", err)
    return
}

fmt.Printf("Status: %d\n", response.StatusCode)
fmt.Printf("Response: %s\n", string(response.Body))
```

### Using Individual Components
```go
// Parse a URL
url, err := client.ParseURL("https://api.example.com:8080/users")
// url.Scheme = "https"
// url.Host = "api.example.com"
// url.Port = 8080
// url.Path = "/users"

// Build a request manually
request := client.BuildGETRequest(url)
// Returns formatted HTTP request string

// Send over socket
rawResponse, err := client.SendRequest("GET", url, "", "")

// Parse the response
response, err := client.ParseResponse(rawResponse)
```

### HTTP Protocol Fundamentals

**Request Structure:**
```
GET /path HTTP/1.1\r\n
Host: example.com\r\n
Connection: close\r\n
\r\n
```

**Response Structure:**
```
HTTP/1.1 200 OK\r\n
Content-Type: application/json\r\n
Content-Length: 27\r\n
\r\n
{"message":"Hello, World!"}
```

### Key Insights

- **`\r\n` line endings**: HTTP requires CRLF (Carriage Return + Line Feed)
- **Empty line separator**: `\r\n\r\n` separates headers from body
- **Content-Length**: Tells the client how many bytes to read for the body
- **Host header**: Required in HTTP/1.1 for virtual hosting
- **TLS wrapping**: HTTPS is just HTTP over an encrypted TLS socket

## 🧪 Testing

Run all tests:
```bash
go test -v
```

Run only unit tests (skip integration tests):
```bash
go test -short
```

Run with coverage:
```bash
go test -cover
go test -coverprofile=coverage.out
go tool cover -html=coverage.out
```

Run benchmarks:
```bash
go test -bench=. -benchmem
```

## 📁 Project Structure
```
.
├── main.go           # Main implementation
├── main_test.go      # Comprehensive test suite
├── README.md         # This file
└── go.mod            # Go module file
```

## 🛠️ Technical Details

### Supported Features

✅ GET and POST methods  
✅ Custom headers  
✅ JSON and form data  
✅ Response parsing (status, headers, body)  
✅ Connection timeouts  

### Limitations

❌ No redirect following  
❌ No chunked transfer encoding  
❌ No compression (gzip, deflate)  
❌ No cookie handling  
❌ No connection pooling (always opens new connection)  
❌ No streaming responses  
❌ Limited to GET and POST  

### Why These Limitations?

This is an educational project focused on understanding core HTTP mechanics. Production HTTP clients need many more features, but adding them would obscure the fundamental concepts this project aims to teach.


## 🤝 Contributing

Contributions are welcome! Here are some ideas:

- Add support for more HTTP methods (PUT, DELETE, PATCH)
- Implement redirect following
- Add chunked transfer encoding support
- Implement connection pooling
- Add request/response interceptors
- Improve error messages

Please open an issue first to discuss what you'd like to change.

##  License

MIT License - feel free to use this code for learning or in your projects.

## Author

Built with ❤️ by @softech as a deep dive into HTTP fundamentals.

Connect with me:
- GitHub: [@itua234](https://github.com/itua234)
- LinkedIn: [itua-osemeilu-4725b2279](https://linkedin.com/in/itua-osemeilu-4725b2279)
- Twitter: [@softechZ3](https://x.com/softechZ3)

## 🙏 Acknowledgments

This project was built to understand what happens when you call `http.Get()` in Go. Special thanks to the Go community for excellent documentation.

---

**⚠️ Note:** This is an educational project. For production use, always use Go's standard `net/http` package, which handles edge cases, security concerns, and performance optimizations that this minimal implementation doesn't address.