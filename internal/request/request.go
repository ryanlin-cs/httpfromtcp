package request

import (
	"errors"
	"fmt"
	"io"
	"log"
	"strings"
)

type Request struct {
	RequestLine RequestLine
	// Header
	// Body
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	var request Request

	rawBytes, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}
	rawRequestLine, _, _ := strings.Cut(string(rawBytes), "\r\n")
	request.RequestLine, err = parseRequestLine(rawRequestLine)
	if err != nil {
		return nil, err
	}

	return &request, nil
}

// Returns zero value if err != nil
func parseRequestLine(s string) (RequestLine, error) {
	// Check http version is 1.1

	var line RequestLine
	parts := strings.Split(s, " ")
	if len(parts) != 3 {
		return RequestLine{}, errors.New(fmt.Sprint("expected 3 parts in request line, but got ", len(parts)))
	}

	line.Method = parts[0]
	if line.Method != "GET" {
		return RequestLine{}, errors.New(fmt.Sprint("expected GET method in request line, but got ", line.Method))
	}

	line.RequestTarget = parts[1]

	fullVersion := parts[2]
	if fullVersion != "HTTP/1.1" {
		return RequestLine{}, fmt.Errorf("expected version HTTP/1.1 in request line, but got '%s'", line.HttpVersion)
	}
	// Invariant: fullVersion == HTTP/1.1
	line.HttpVersion = strings.Split(fullVersion, "/")[1]
	if line.HttpVersion != "1.1" {
		log.Fatalf("internal parsing error: HttpVersion is not 1.1: '%s'", line.HttpVersion)
	}

	return line, nil
}
