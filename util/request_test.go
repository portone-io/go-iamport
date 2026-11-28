package util

import (
	"errors"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type trackedBody struct {
	*strings.Reader
	closed bool
}

func (b *trackedBody) Close() error {
	b.closed = true
	return nil
}

func TestFormRequiresJSONObject(t *testing.T) {
	if body, err := encodeForm([]byte("{}")); err != nil || body != "" {
		t.Errorf("empty object encoded as %q, error = %v", body, err)
	}
	for _, invalid := range []string{"", "tag=a&tag=b", `{"id":"a=b"`, "null"} {
		if _, err := encodeForm([]byte(invalid)); err == nil {
			t.Errorf("accepted invalid form input %q", invalid)
		}
	}
}

func TestTransportError(t *testing.T) {
	want := errors.New("transport failed")
	client := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, want
	})}
	if _, err := Call(client, "", "https://example.test", GET); !errors.Is(err, want) {
		t.Errorf("got %v, want transport error", err)
	}
}

func TestCloseErrorResponse(t *testing.T) {
	body := &trackedBody{Reader: strings.NewReader("")}
	client := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusUnauthorized, Body: body}, nil
	})}
	if _, err := Call(client, "", "https://example.test", GET); err == nil || err.Error() != ErrStatusUnauthorized {
		t.Errorf("unexpected error %v", err)
	}
	if !body.closed {
		t.Error("response body was left open")
	}
}
