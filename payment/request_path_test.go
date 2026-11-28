package payment

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"

	model "github.com/iamport/interface/gen_src/go/v1/payment"
)

func TestStatusPathAndSorting(t *testing.T) {
	const value = "a /?#%"
	for _, tc := range []struct {
		status, path string
	}{
		{"", "/payments/status/all"},
		{value, "/payments/status/a%20%2F%3F%23%25"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if got := r.URL.EscapedPath(); got != tc.path {
					t.Errorf("path = %q, want %q", got, tc.path)
				}
				want := url.Values{"sorting": {"a&b +"}}
				if got := r.URL.Query(); !reflect.DeepEqual(got, want) {
					t.Errorf("query = %v, want %v", got, want)
				}
				w.Write([]byte("{}"))
			}))
			defer server.Close()
			_, err := GetByStatus(server.Client(), server.URL, "", &model.PaymentStatusRequest{Status: tc.status, Sorting: "a&b +"})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestMerchantLookupsRejectDotStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request: %s", r.URL)
	}))
	defer server.Close()
	for _, status := range []string{".", ".."} {
		if _, err := GetByMerchantUID(server.Client(), server.URL, "", &model.PaymentMerchantUidRequest{MerchantUid: "id", Status: status}); err == nil {
			t.Errorf("GetByMerchantUID accepted status %q", status)
		}
		if _, err := GetByMerchantUIDs(server.Client(), server.URL, "", &model.PaymentsMerchantUidRequest{MerchantUid: "id", Status: status}); err == nil {
			t.Errorf("GetByMerchantUIDs accepted status %q", status)
		}
	}
}
