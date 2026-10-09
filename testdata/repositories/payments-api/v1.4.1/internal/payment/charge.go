package payment

import "errors"

var ErrGatewayUnavailable = errors.New("gateway connection refused")

func Charge() error {
	return ErrGatewayUnavailable
}

func Retryable() bool {
	return true
}
