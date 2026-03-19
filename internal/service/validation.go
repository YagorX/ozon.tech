package shortener

import (
	"errors"
	"net/url"
	"strings"
)

func normalizeURL(raw string) (string, error) {
	u, err := url.ParseRequestURI(strings.TrimSpace(raw))
	if err != nil {
		return "", err
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return "", errors.New("url scheme must be http or https")
	}
	if u.Host == "" {
		return "", errors.New("url host is empty")
	}

	return u.String(), nil
}

func isValidShortCode(v string) bool {
	if len(v) != shortCodeLength {
		return false
	}

	for _, ch := range v {
		if !(ch >= 'a' && ch <= 'z' ||
			ch >= 'A' && ch <= 'Z' ||
			ch >= '0' && ch <= '9' ||
			ch == '_') {
			return false
		}
	}

	return true
}
