package shared

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/imroc/req/v3"
	"net/http"
	"strings"
	"time"
)

type AdditionalHeader func(headers *map[string]string)

func ApiClient(secretKey string, baseUrl string, additionalHeaders ...AdditionalHeader) *req.Client {
	return ApiClientWithRetries(secretKey, baseUrl, NewRetries(), additionalHeaders...)
}

func ApiClientWithRetries(secretKey string, baseUrl string, retries *Retries, additionalHeaders ...AdditionalHeader) *req.Client {
	client := req.C().SetBaseURL(baseUrl).
		SetCommonBasicAuth(secretKey, "").
		SetTimeout(10*time.Second).
		SetRedirectPolicy(writesDoNotFollowRedirects, req.DefaultRedirectPolicy()).
		SetResponseBodyTransformer(markWholeBodyRead).
		WrapRoundTrip(retries.roundTrip).
		SetHTTP2ReadIdleTimeout(30 * time.Second)
	headers := make(map[string]string)
	for _, opt := range additionalHeaders {
		opt(&headers)
	}
	for key, value := range headers {
		client.SetCommonHeader(key, value)
	}
	return client
}

func writesDoNotFollowRedirects(_ *http.Request, via []*http.Request) error {
	if isWrite(via[0].Method) {
		return http.ErrUseLastResponse
	}
	return nil
}

func AssertOk[T interface{}](result *req.Response, err error, data *T) (*T, error) {
	err = AssertOkWithoutResult(result, err)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func AssertOkNoBody(result *req.Response, err error) error {
	err = AssertOkWithoutResult(result, err)
	if err != nil {
		return err
	}
	return nil
}

func AssertOkMap[T interface{}](result *req.Response, err error, data map[string]T) (map[string]T, error) {
	err = AssertOkWithoutResult(result, err)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func AssertOkArray[T interface{}](result *req.Response, err error, data *[]T) ([]T, error) {
	err = AssertOkWithoutResult(result, err)
	if err != nil {
		return nil, err
	}
	return *data, nil
}

func AssertOkWithoutResult(result *req.Response, err error) error {
	failure := failureOf(result, err)
	if failure == nil {
		return nil
	}
	c := callOf(result)
	if c == nil || c.idempotencyKey == "" {
		return failure
	}
	details := WriteFailure{IdempotencyKey: c.idempotencyKey, OutcomeIsUnknown: c.outcomeIsUnknown}
	if err == nil {
		details.Status = result.StatusCode
	}
	var seatsioError *SeatsioError
	if errors.As(failure, &seatsioError) {
		seatsioError.WriteFailure = details
		return seatsioError
	}
	return &RequestError{Err: failure, WriteFailure: details}
}

func failureOf(result *req.Response, err error) error {
	if err != nil {
		return err
	}
	if result.IsSuccessState() {
		return nil
	}
	if strings.Contains(result.GetHeader("content-type"), "application/json") {
		errorResponse := &SeatsioErrorResponse{}
		err := json.Unmarshal(result.Bytes(), errorResponse)
		if err != nil {
			return err
		}
		if len(errorResponse.Errors) > 0 {
			return &SeatsioError{Message: errorResponse.Errors[0].Message, Code: errorResponse.Errors[0].Code}
		}
	}
	return fmt.Errorf("server returned error %v. Body: %v", result.StatusCode, string(result.Bytes()))
}

func WithAdditionalHeader(key string, value string) AdditionalHeader {
	return func(headers *map[string]string) {
		(*headers)[key] = value
	}
}
