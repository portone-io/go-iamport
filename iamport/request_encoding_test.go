package iamport

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
	"time"

	"github.com/iamport/go-iamport/authenticate"
)

func TestFormAndBatchEncoding(t *testing.T) {
	key, secret := "key &+%", "secret:,\\\"한"
	const merchant = "order: a,b &+#%"
	const customData = `{"note":"gift & card"}`
	ids := []string{"first", "id &+#%한", "first"}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/users/getToken":
			if err := r.ParseForm(); err != nil {
				t.Error(err)
			}
			want := url.Values{"imp_key": {key}, "imp_secret": {secret}}
			if !reflect.DeepEqual(r.PostForm, want) {
				t.Errorf("form = %v, want %v", r.PostForm, want)
			}
			fmt.Fprint(w, `{"code":0,"response":{"access_token":"local","expired_at":2100000000}}`)
		case "/payments/prepare":
			if err := r.ParseForm(); err != nil {
				t.Error(err)
			}
			want := url.Values{"merchant_uid": {merchant}, "amount": {"12.5"}}
			if !reflect.DeepEqual(r.PostForm, want) {
				t.Errorf("form = %v, want %v", r.PostForm, want)
			}
			fmt.Fprint(w, `{"code":0,"response":{}}`)
		case "/subscribe/payments/again":
			if err := r.ParseForm(); err != nil {
				t.Error(err)
			}
			want := url.Values{
				"customer_uid": {"customer"}, "merchant_uid": {merchant}, "amount": {"12"},
				"interest_free_by_merchant": {"true"}, "custom_data": {customData},
			}
			if !reflect.DeepEqual(r.PostForm, want) {
				t.Errorf("form = %v, want %v", r.PostForm, want)
			}
			fmt.Fprint(w, `{"code":0,"response":{}}`)
		case "/payments", "/subscribe/customers":
			name := "imp_uid[]"
			if r.URL.Path == "/subscribe/customers" {
				name = "customer_uid[]"
			}
			if got := r.URL.Query(); !reflect.DeepEqual(got, url.Values{name: ids}) {
				t.Errorf("%s query = %v, want %v", r.URL.Path, got, ids)
			}
			fmt.Fprint(w, `{"code":0,"response":[]}`)
		default:
			t.Errorf("unexpected route %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client, err := NewIamport(server.URL, key, secret)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.GetPaymentsImpUIDs(ids); err != nil {
		t.Fatal(err)
	}
	if _, err := client.GetMultipleBillingKeysByCustomer(ids); err != nil {
		t.Fatal(err)
	}
	if _, err := client.PreparePayment(merchant, 12.5); err != nil {
		t.Fatal(err)
	}
	if _, err := client.AgainPayment("customer", merchant, 12, 0, "", "", "", "", "", "", 0, true, customData, ""); err != nil {
		t.Fatal(err)
	}
}

func TestPathParameters(t *testing.T) {
	requests := make(chan *http.Request, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case requests <- r:
		default:
			t.Error("unexpected additional request")
		}
		fmt.Fprint(w, `{"code":0}`)
	}))
	defer server.Close()
	sdk := &Iamport{Authenticate: &authenticate.Authenticate{
		Client: server.Client(), APIUrl: server.URL, Token: "local", Expired: time.Now().Add(time.Hour),
	}}

	const encoded = "order%20+%2F%3F%23%25~"
	const text = "a &+#%"
	routes := []struct {
		name  string
		path  string
		query url.Values
		call  func(string) (interface{}, error)
	}{
		{
			name: "payment",
			path: "/payments/" + encoded,
			call: func(id string) (interface{}, error) {
				return sdk.GetPaymentImpUID(id)
			},
		},
		{
			name: "payment balance",
			path: "/payments/" + encoded + "/balance",
			call: func(id string) (interface{}, error) {
				return sdk.GetPaymentBalanceImpUID(id)
			},
		},
		{
			name: "prepared payment",
			path: "/payments/prepare/" + encoded,
			call: func(id string) (interface{}, error) {
				return sdk.GetPreparePayment(id)
			},
		},
		{
			name: "merchant, omitted status",
			path: "/payments/find/" + encoded,
			call: func(id string) (interface{}, error) {
				return sdk.GetPaymentMerchantUID(id, "", "")
			},
		},
		{
			name: "merchant list, omitted status",
			path: "/payments/findAll/" + encoded,
			call: func(id string) (interface{}, error) {
				return sdk.GetPaymentsMerchantUID(id, "", "", 0)
			},
		},
		{
			name: "merchant list with status",
			path: "/payments/findAll/" + encoded + "/paid",
			call: func(id string) (interface{}, error) {
				return sdk.GetPaymentsMerchantUID(id, "paid", "", 0)
			},
		},
		{
			name: "certification",
			path: "/certifications/" + encoded,
			call: func(id string) (interface{}, error) {
				return sdk.GetCertificationByImpUID(id)
			},
		},
		{
			name: "delete certification",
			path: "/certifications/" + encoded,
			call: func(id string) (interface{}, error) {
				return sdk.DeleteCertificationByImpUID(id)
			},
		},
		{
			name: "merchant schedule",
			path: "/subscribe/payments/schedule/" + encoded,
			call: func(id string) (interface{}, error) {
				return sdk.GetScheduledPaymentByMerchantUID(id)
			},
		},
		{
			name:  "customer schedule",
			path:  "/subscribe/payments/schedule/customers/" + encoded,
			query: url.Values{"page": {"1"}, "from": {"0"}, "to": {"0"}, "schedule-status": {text}},
			call: func(id string) (interface{}, error) {
				return sdk.GetScheduledPaymentByCustomerUID(id, 1, 0, 0, text)
			},
		},
		{
			name: "get billing key",
			path: "/subscribe/customers/" + encoded,
			call: func(id string) (interface{}, error) {
				return sdk.GetBillingKeyByCustomer(id)
			},
		},
		{
			name: "create billing key",
			path: "/subscribe/customers/" + encoded,
			call: func(id string) (interface{}, error) {
				return sdk.InsertBillingKeyByCustomer(id, "", "", "", "", "", "", "", "", "", "")
			},
		},
		{
			name:  "delete billing key",
			path:  "/subscribe/customers/" + encoded,
			query: url.Values{"reason": {text}, "extra[requester]": {text}},
			call: func(id string) (interface{}, error) {
				return sdk.DeleteBillingKey(id, text, text)
			},
		},
		{
			name: "customer payments",
			path: "/subscribe/customers/" + encoded + "/payments",
			call: func(id string) (interface{}, error) {
				return sdk.GetPaymentsByCustomer(id, 1)
			},
		},
		{
			name:  "customer schedules",
			path:  "/subscribe/customers/" + encoded + "/schedules",
			query: url.Values{"page": {"1"}, "from": {"0"}, "to": {"0"}, "schedule-status": {text}},
			call: func(id string) (interface{}, error) {
				return sdk.GetScheduledPaymentListByCustomerUID(id, 1, 0, 0, text)
			},
		},
	}
	for _, route := range routes {
		t.Run(route.name, func(t *testing.T) {
			if _, err := route.call("order +/?#%~"); err != nil {
				t.Fatal(err)
			}
			select {
			case r := <-requests:
				if got := r.URL.EscapedPath(); got != route.path {
					t.Errorf("path = %q, want %q", got, route.path)
				}
				if route.query != nil && !reflect.DeepEqual(r.URL.Query(), route.query) {
					t.Errorf("query = %v, want %v", r.URL.Query(), route.query)
				}
			default:
				t.Fatal("expected a request")
			}
			for _, invalid := range []string{"", ".", ".."} {
				if _, err := route.call(invalid); err == nil {
					t.Errorf("accepted ID %q", invalid)
				}
				select {
				case <-requests:
					t.Fatalf("dispatched a request for ID %q", invalid)
				default:
				}
			}
		})
	}
}
