package cmdline

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
)

// ParseServerAndPort parses the server address and extracts the port if it's embedded in the server string.
// It expects serverAddr to be in the format 'host:port' or 'scheme://host:port'.
// It returns the host, the port, and an error if parsing fails.
// If no port is found, it returns port 0.
func ParseServerAndPort(serverAddr string) (string, int, error) {
	if serverAddr == "" {
		return "", 0, nil
	}

	host := serverAddr
	// Handle scheme like http://
	if i := strings.Index(host, "://"); i != -1 {
		host = host[i+3:]
	}

	h, p, err := net.SplitHostPort(host)
	if err != nil {
		// If it fails, it's likely because there is no port.
		// We can treat the whole string as the host.
		return host, 0, nil
	}

	port, err := strconv.Atoi(p)
	if err != nil {
		return "", 0, fmt.Errorf("invalid port '%s' in server address: %w", p, err)
	}

	return h, port, nil
}

// ParseCmd splits a command string into arguments, respecting quotes.
// It handles whitespace as a separator, but not within single ('') or double ("") quotes.
func ParseCmd(cmd string) ([]string, error) {
	var args []string
	var current strings.Builder
	inQuote := false
	inDoubleQuote := false

	// Trim leading/trailing whitespace
	cmd = strings.TrimSpace(cmd)

	for _, r := range cmd {
		switch {
		case r == '\'' && !inDoubleQuote:
			inQuote = !inQuote
		case r == '"' && !inQuote:
			inDoubleQuote = !inDoubleQuote
		case (r == ' ' || r == '\t') && !inQuote && !inDoubleQuote:
			if current.Len() > 0 {
				args = append(args, current.String())
				current.Reset()
			}
		default:
			current.WriteRune(r)
		}
	}

	if current.Len() > 0 {
		args = append(args, current.String())
	}

	if inQuote {
		return nil, errors.New("unterminated single quote")
	}
	if inDoubleQuote {
		return nil, errors.New("unterminated double quote")
	}

	return args, nil
}
