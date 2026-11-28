package apipath

import (
	"errors"
	"net/url"
)

// Append adds each value to the endpoint as a single required path segment.
func Append(endpoint string, values ...string) (string, error) {
	for _, value := range values {
		if value == "" || value == "." || value == ".." {
			return "", errors.New("iamport: invalid path segment")
		}
		endpoint += "/" + url.PathEscape(value)
	}
	return endpoint, nil
}
