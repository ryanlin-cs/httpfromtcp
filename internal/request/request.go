package request

import (
	"errors"
	"fmt"
	"io"
	"log"
	"slices"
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
	rawReq, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	rawReqLine, _, _ := strings.Cut(string(rawReq), "\r\n")
	reqLine, err := parseRequestLine(rawReqLine)
	if err != nil {
		return nil, err
	}

	return &Request{
		RequestLine: reqLine}, nil
}

// Returns zero value if err != nil
func parseRequestLine(s string) (RequestLine, error) {
	parts := strings.Split(s, " ")
	if len(parts) != 3 {
		return RequestLine{}, errors.New(fmt.Sprint("expected 3 parts in request line, but got ", len(parts)))
	}

	method := parts[0]
	supportedMethods := []string{"GET", "POST", "PUT", "DELETE"}
	if !slices.Contains(supportedMethods, method) {
		return RequestLine{}, errors.New(fmt.Sprint("Unsupported method in request line:", method))
	}

	target := parts[1]

	fullVersion := parts[2]
	if fullVersion != "HTTP/1.1" {
		return RequestLine{}, fmt.Errorf("expected version HTTP/1.1 in request line, but got '%s'", fullVersion)
	}
	// Invariant: fullVersion == HTTP/1.1
	httpVersion := strings.Split(fullVersion, "/")[1]
	if httpVersion != "1.1" {
		log.Fatalf("internal parsing error: HttpVersion is not 1.1: '%s'", httpVersion)
	}

	return RequestLine{
		Method:        method,
		RequestTarget: target,
		HttpVersion:   httpVersion,
	}, nil
}
