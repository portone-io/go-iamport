package util

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/ioutil"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	CodeOK = 0

	ErrStatusUnauthorized = "iamport: unauthorized"
	ErrStatusNotFound     = "iamport: invalid imp_uid"
	ErrUnknown            = "iamport: unknown error"

	HeaderContentType     = "Content-Type"
	HeaderContentTypeForm = "application/x-www-form-urlencoded"
	HeaderContentTypeJson = "application/json"
	HeaderAuthorization   = "Authorization"

	GET    = "GET"
	POST   = "POST"
	PUT    = "PUT"
	DELETE = "DELETE"
)

var logger *log.Logger

func init() {
	logger = log.New(os.Stderr, "xxx: ", log.Ldate|log.Ltime|log.Lshortfile)
}

type Method string

func Call(client *http.Client, token string, url string, method Method) ([]byte, error) {
	req, err := http.NewRequest(string(method), url, nil)

	if err != nil {
		return []byte{}, err
	}

	req.Header.Set(HeaderAuthorization, token)

	res, err := call(client, req)
	if err != nil {
		return []byte{}, err
	}

	return res, nil
}

func encodeForm(param []byte) (string, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(param, &fields); err != nil {
		return "", err
	}
	if fields == nil {
		return "", errors.New("iamport: expected a JSON object for form data")
	}
	form := url.Values{}
	for key, raw := range fields {
		value := string(raw)
		if raw[0] == '"' {
			if err := json.Unmarshal(raw, &value); err != nil {
				return "", err
			}
		}
		form.Set(key, value)
	}
	return form.Encode(), nil
}

// CallWithForm encodes the fields of a JSON object as URL-encoded form data.
func CallWithForm(client *http.Client, token string, endpoint string, method Method, param []byte) ([]byte, error) {
	body, err := encodeForm(param)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(string(method), endpoint, strings.NewReader(body))
	if err != nil {
		return []byte{}, err
	}

	req.Header.Set(HeaderAuthorization, token)
	req.Header.Set(HeaderContentType, HeaderContentTypeForm)

	res, err := call(client, req)
	if err != nil {
		return []byte{}, err
	}

	return res, nil
}

func CallWithJson(client *http.Client, token string, url string, method Method, param []byte) ([]byte, error) {
	req, err := http.NewRequest(string(method), url, bytes.NewReader(param))
	if err != nil {
		return []byte{}, err
	}

	req.Header.Set(HeaderAuthorization, token)
	req.Header.Set(HeaderContentType, HeaderContentTypeJson)

	res, err := call(client, req)
	if err != nil {
		return []byte{}, err
	}

	return res, nil
}

func call(client *http.Client, req *http.Request) ([]byte, error) {
	res, err := client.Do(req)
	if err != nil {
		return []byte{}, err
	}
	defer func() {
		if err := res.Body.Close(); err != nil {
			logger.Printf("res.body.close: %v", err)
		}
	}()
	if err := errorHandler(res); err != nil {
		return []byte{}, err
	}

	resBody, err := ioutil.ReadAll(res.Body)
	if err != nil {
		return []byte{}, err
	}

	return resBody, nil
}

func GetQueryPrefix(isFirst *bool) string {
	if *isFirst {
		*isFirst = false
		return "?"
	} else {
		return "&"
	}
}

func ValidateStatusParameter(src string) bool {
	if src == "" || src == StatusReady || src == StatusAll || src == StatusPaid || src == StatusFailed || src == StatusCanceled {
		return true
	}

	return false
}

func ValidateSortParameter(src string) bool {
	if src == "" || src == SortDESCStarted || src == SortASCStarted || src == SortDESCPaid || src == SortASCPaid || src == SortASCUpdated || src == SortDESCUpdated {
		return true
	}

	return false
}

func errorHandler(res *http.Response) error {
	switch res.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusUnauthorized:
		return errors.New(ErrStatusUnauthorized)
	case http.StatusNotFound:
		return errors.New(ErrStatusNotFound)
	default:
		return errors.New(ErrUnknown)
	}
}

func GetRandomString(length int) string {
	rand.Seed(time.Now().UnixNano())
	chars := []rune("ABCDEFGHIJKLMNOPQRSTUVEWXYZabcdefghijklmnopqrstuvewxyz0123456789")
	var stringBuilder strings.Builder
	for i := 0; i < length; i++ {
		stringBuilder.WriteRune(chars[rand.Intn(len(chars))])
	}

	return stringBuilder.String()
}

func GetJoinString(values ...string) string {
	valuesCount := len(values)
	urls := make([]string, valuesCount)

	for _, s := range values {
		urls = append(urls, s)
	}

	url := strings.Join(urls, "")
	return url
}
