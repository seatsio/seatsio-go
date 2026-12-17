package shared

import "errors"

type SeatsioErrorTO struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type SeatsioErrorResponse struct {
	Errors []SeatsioErrorTO `json:"errors"`
}

type WriteFailure struct {
	IdempotencyKey   string
	OutcomeIsUnknown bool
	Status           int
}

func (w *WriteFailure) writeFailure() *WriteFailure {
	return w
}

type SeatsioError struct {
	Code    string
	Message string
	WriteFailure
}

func (m *SeatsioError) Error() string {
	return m.Message
}

type RequestError struct {
	Err error
	WriteFailure
}

func (e *RequestError) Error() string {
	return e.Err.Error()
}

func (e *RequestError) Unwrap() error {
	return e.Err
}

func WriteFailureOf(err error) (*WriteFailure, bool) {
	var failure interface{ writeFailure() *WriteFailure }
	if errors.As(err, &failure) && failure.writeFailure().IdempotencyKey != "" {
		return failure.writeFailure(), true
	}
	return nil, false
}
