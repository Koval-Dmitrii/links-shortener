package link

import (
	"net"
	"net/url"
	"strings"

	"github.com/Koval-Dmitrii/links-shortener/internal/apperrors"
)

func NormalizeURL(rawURL string) (string, error) {
	rawURL = strings.TrimSpace(rawURL)

	if rawURL == "" {
		return "", apperrors.ErrInvalidURL
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", apperrors.ErrInvalidURL
	}

	if parsed.Scheme == "" || parsed.Host == "" {
		return "", apperrors.ErrInvalidURL
	}

	parsed.Scheme = strings.ToLower(parsed.Scheme)

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", apperrors.ErrInvalidURL
	}

	host := strings.ToLower(parsed.Hostname())
	port := parsed.Port()

	if (parsed.Scheme == "http" && port == "80") || (parsed.Scheme == "https" && port == "443") {
		port = ""
	}

	if port != "" {
		parsed.Host = net.JoinHostPort(host, port)
	} else {
		parsed.Host = host
	}

	if parsed.Path == "" {
		parsed.Path = "/"
	}

	parsed.Fragment = ""

	return parsed.String(), nil
}
