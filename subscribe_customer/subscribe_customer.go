package subscribe_customer

import (
	"net/http"
	urllib "net/url"
	"strconv"
	"strings"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/iamport/go-iamport/internal/apipath"
	"github.com/iamport/go-iamport/util"

	subscribe_dup "github.com/iamport/interface/gen_src/go/v1/subscribe"
	subscribe "github.com/iamport/interface/gen_src/go/v1/subscribe_customers"
)

const (
	URLSubscribe = "/subscribe"
	URLCustomers = "/customers"
	URLPayments  = "/payments"
	URLSchedules = "/schedules"

	URLParamCustomerUID    = "customer_uid[]="
	URLParamReason         = "reason="
	URLParamRequester      = "requester="
	URLParamPage           = "page="
	URLParamFrom           = "from="
	URLParamTo             = "to="
	URLParamScheduleStatus = "schedule-status="
)

// GetMultipleBillingKeysByCustomer - GET /subscribe/customers
// 여러 빌링키를 한 번에 조회하는 API
func GetMultipleBillingKeysByCustomer(client *http.Client, apiDomain string, token string, params *subscribe.GetMultipleCustomerBillingKeyRequest) (*subscribe.GetMultipleCustomerBillingKeyResponse, error) {
	urls := []string{apiDomain, URLSubscribe, URLCustomers}

	isFirstQuery := true
	for _, customerUID := range params.GetCustomerUid() {
		urls = append(urls, util.GetQueryPrefix(&isFirstQuery), URLParamCustomerUID, urllib.QueryEscape(customerUID))
	}
	urlGetBillingkeys := strings.Join(urls, "")

	res, err := util.Call(client, token, urlGetBillingkeys, util.GET)
	if err != nil {
		return nil, err
	}

	getBillingKeysRes := subscribe.GetMultipleCustomerBillingKeyResponse{}
	err = util.Unmarshaler.Unmarshal(res, &getBillingKeysRes)
	if err != nil {
		return nil, err
	}

	return &getBillingKeysRes, nil
}

// DeleteBillingKey - DELETE /subscribe/customers/{customer_uid}
// 해당 빌링키 삭제
func DeleteBillingKey(client *http.Client, apiDomain string, token string, params *subscribe.DeleteCustomerBillingKeyRequest) (*subscribe.DeleteCustomerBillingKeyResponse, error) {
	endpoint, err := apipath.Append(apiDomain+URLSubscribe+URLCustomers, params.GetCustomerUid())
	if err != nil {
		return nil, err
	}
	query := urllib.Values{"reason": {params.GetReason()}, "extra[requester]": {params.GetRequester()}}
	res, err := util.Call(client, token, endpoint+"?"+query.Encode(), util.DELETE)
	if err != nil {
		return nil, err
	}

	deleteBillingKeyRes := subscribe.DeleteCustomerBillingKeyResponse{}
	err = util.Unmarshaler.Unmarshal(res, &deleteBillingKeyRes)
	if err != nil {
		return nil, err
	}

	return &deleteBillingKeyRes, nil
}

// GetBillingKeyByCustomer - GET /subscribe/customers/{customer_uid}
// 구매자 빌링키 조회하는 API
func GetBillingKeyByCustomer(client *http.Client, apiDomain string, token string, params *subscribe.GetCustomerBillingKeyRequest) (*subscribe.GetCustomerBillingKeyResponse, error) {
	urls, err := apipath.Append(apiDomain+URLSubscribe+URLCustomers, params.GetCustomerUid())
	if err != nil {
		return nil, err
	}

	res, err := util.Call(client, token, urls, util.GET)
	if err != nil {
		return nil, err
	}

	getBillingKeyRes := subscribe.GetCustomerBillingKeyResponse{}
	err = util.Unmarshaler.Unmarshal(res, &getBillingKeyRes)
	if err != nil {
		return nil, err
	}

	return &getBillingKeyRes, nil
}

// InsertBillingKeyByCustomer - POST /subscribe/customers/{customer_uid}
// 구매자 빌링키 입력하는 API
func InsertBillingKeyByCustomer(client *http.Client, apiDomain string, token string, params *subscribe.InsertCustomerBillingKeyRequest) (*subscribe.InsertCustomerBillingKeyResponse, error) {
	urls, err := apipath.Append(apiDomain+URLSubscribe+URLCustomers, params.GetCustomerUid())
	if err != nil {
		return nil, err
	}

	marshaler := protojson.MarshalOptions{
		UseProtoNames: true,
	}
	jsonBytes, err := marshaler.Marshal(params)
	if err != nil {
		return nil, err
	}

	res, err := util.CallWithJson(client, token, urls, util.POST, jsonBytes)
	if err != nil {
		return nil, err
	}

	insertBillingKeyRes := subscribe.InsertCustomerBillingKeyResponse{}
	err = util.Unmarshaler.Unmarshal(res, &insertBillingKeyRes)
	if err != nil {
		return nil, err
	}

	return &insertBillingKeyRes, nil
}

// GetPaymentsByCustomer - GET /subscribe/customers/{customer_uid}/payments
// 여러 빌링키를 한 번에 조회하는 API
func GetPaymentsByCustomer(client *http.Client, apiDomain string, token string, params *subscribe.GetPaidByBillingKeyListRequest) (*subscribe.GetPaidByBillingKeyListResponse, error) {
	endpoint, err := apipath.Append(apiDomain+URLSubscribe+URLCustomers, params.GetCustomerUid())
	if err != nil {
		return nil, err
	}
	urls := []string{endpoint, URLPayments}

	isFirstQuery := true
	urls = append(urls, []string{util.GetQueryPrefix(&isFirstQuery), URLParamPage, strconv.Itoa(int(params.GetPage()))}...)
	urlGetBillingkeys := strings.Join(urls, "")

	res, err := util.Call(client, token, urlGetBillingkeys, util.GET)
	if err != nil {
		return nil, err
	}

	getPaymentRecordRes := subscribe.GetPaidByBillingKeyListResponse{}
	err = util.Unmarshaler.Unmarshal(res, &getPaymentRecordRes)
	if err != nil {
		return nil, err
	}

	return &getPaymentRecordRes, nil
}

// GetScheduledPaymentByCustomerUID - GET /subscribe/customers/{customer_uid}/schedules
// 예약한 결제 내역을 가져옵니다
func GetScheduledPaymentByCustomerUID(client *http.Client, apiDomain string, token string, params *subscribe_dup.GetPaymentScheduleByCustomerRequest) (*subscribe_dup.GetPaymentScheduleByCustomerResponse, error) {
	endpoint, err := apipath.Append(apiDomain+URLSubscribe+URLCustomers, params.GetCustomerUid())
	if err != nil {
		return nil, err
	}
	urls := []string{endpoint, URLSchedules}

	isFirstQuery := true
	urls = append(urls, []string{util.GetQueryPrefix(&isFirstQuery), URLParamPage, strconv.Itoa(int(params.GetPage()))}...)
	urls = append(urls, []string{util.GetQueryPrefix(&isFirstQuery), URLParamFrom, strconv.Itoa(int(params.GetFrom()))}...)
	urls = append(urls, []string{util.GetQueryPrefix(&isFirstQuery), URLParamTo, strconv.Itoa(int(params.GetTo()))}...)
	urls = append(urls, []string{util.GetQueryPrefix(&isFirstQuery), URLParamScheduleStatus, urllib.QueryEscape(params.GetScheduleStatus())}...)
	urlGetSchedule := strings.Join(urls, "")

	res, err := util.Call(client, token, urlGetSchedule, util.GET)
	if err != nil {
		return nil, err
	}

	scheduleRes := subscribe_dup.GetPaymentScheduleByCustomerResponse{}
	err = util.Unmarshaler.Unmarshal(res, &scheduleRes)
	if err != nil {
		return nil, err
	}

	return &scheduleRes, nil
}
