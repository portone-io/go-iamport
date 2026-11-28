package authenticate

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTokenRefreshErrors(t *testing.T) {
	for _, tc := range []struct {
		body, want string
	}{
		{`{"code":-1,"message":"invalid credentials"}`, `iamport: token request failed (code -1, message "invalid credentials")`},
		{`{"code":0,"response":null}`, "iamport: missing access token in response"},
		{`{"code":0,"response":{}}`, "iamport: missing access token in response"},
	} {
		t.Run(tc.body, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				io.WriteString(w, tc.body)
			}))
			defer server.Close()
			auth := Authenticate{Client: server.Client(), APIUrl: server.URL, RestAPIKeyAndSecret: []byte("{}")}
			if token, err := auth.GetToken(); token != "" || err == nil || err.Error() != tc.want {
				t.Errorf("got (%q, %v), want empty token and %q", token, err, tc.want)
			}
		})
	}
}
