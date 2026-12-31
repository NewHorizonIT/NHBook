package usecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/NewHorizonIT/nhbook-api/internal/modules/payment/application"
	"github.com/NewHorizonIT/nhbook-api/internal/modules/payment/application/usecase"
	"github.com/NewHorizonIT/nhbook-api/pkg/errs"
	"github.com/google/uuid"
)

// Without the order port or the gateway, nothing may be read or changed: the repository is nil too.
func TestPaymentsWithoutPorts(t *testing.T) {
	_, createErr := usecase.NewCreatePaymentUsecase(nil, nil).Execute(context.Background(),
		&application.CreatePaymentDTO{OrderID: uuid.NewString(), IdempotencyKey: "key"})
	_, processErr := usecase.NewProcessPaymentUsecase(nil, nil).Execute(context.Background(),
		&application.ProcessPaymentDTO{PaymentID: uuid.NewString()})

	for name, err := range map[string]error{"create": createErr, "process": processErr} {
		var domainErr *errs.DomainError
		if !errors.As(err, &domainErr) || domainErr.StatusCode != http.StatusNotImplemented {
			t.Errorf("%s: err = %v, want 501", name, err)
		}
	}
}
