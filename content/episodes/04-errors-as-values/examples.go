package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// parsePort reports invalid user input as an ordinary error.
func parsePort(text string) (int, error) {
	n, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("parse port %q: %w", text, err)
	}
	if n < 1 || n > 65535 {
		return 0, fmt.Errorf("port %d outside valid range", n)
	}
	return n, nil
}

// loadConfig illustrates forwarding an error with additional context.
func loadConfig(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("load configuration: %w", err)
	}
	return strings.TrimSpace(string(data)), nil
}

func main() {
	port, err := parsePort("8080")
	if err != nil {
		panic(err)
	} // main-only demonstration; not the preferred policy for ordinary errors
	fmt.Println("port:", port)

	_, err = parsePort("bad")
	fmt.Println("invalid port reported:", err != nil)

	_, err = loadConfig("example-file-that-does-not-exist-episode-04.conf")
	fmt.Println("missing file recognized:", errors.Is(err, os.ErrNotExist))

	// Some APIs can return data and an error at once.
	buf := make([]byte, 4)
	n, err := strings.NewReader("hi").Read(buf)
	fmt.Println("read:", string(buf[:n]), "error is nil:", err == nil)
	_, err = strings.NewReader("").Read(buf)
	fmt.Println("empty reader returned EOF:", errors.Is(err, io.EOF))
}
