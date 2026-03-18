package oncall

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// DSN holds the parsed components of a DSN string.
type DSN struct {
	PublicKey string
	Host      string
	ProjectID string
	Endpoint  string
}

// ParseDSN parses a DSN string into its components.
//
// DSN format: https://<publicKey>@errors.oncallteams.com/api/<projectId>/store
func ParseDSN(dsn string) (*DSN, error) {
	if dsn == "" {
		return nil, errors.New("oncall: DSN cannot be empty")
	}

	parsed, err := url.Parse(dsn)
	if err != nil {
		return nil, fmt.Errorf("oncall: invalid DSN URL: %w", err)
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, fmt.Errorf("oncall: invalid DSN scheme %q, expected 'https'", parsed.Scheme)
	}

	publicKey := parsed.User.Username()
	if publicKey == "" {
		return nil, errors.New("oncall: DSN must contain a public key (username component)")
	}

	host := parsed.Hostname()
	if host == "" {
		return nil, errors.New("oncall: DSN must contain a host")
	}

	// Parse path: /api/<projectId>/store
	path := strings.Trim(parsed.Path, "/")
	parts := strings.Split(path, "/")
	if len(parts) < 3 || parts[0] != "api" || parts[len(parts)-1] != "store" {
		return nil, fmt.Errorf("oncall: invalid DSN path %q, expected /api/<projectId>/store", parsed.Path)
	}

	projectID := parts[1]

	// Build endpoint without credentials
	hostWithPort := host
	if parsed.Port() != "" {
		hostWithPort = host + ":" + parsed.Port()
	}
	endpoint := fmt.Sprintf("%s://%s/api/%s/store", parsed.Scheme, hostWithPort, projectID)

	return &DSN{
		PublicKey: publicKey,
		Host:      host,
		ProjectID: projectID,
		Endpoint:  endpoint,
	}, nil
}
