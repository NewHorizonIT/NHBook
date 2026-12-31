package domain_test

import (
	"errors"
	"testing"
	"time"

	"github.com/NewHorizonIT/nhbook-api/internal/modules/book/domain"
	"github.com/shopspring/decimal"
)

func TestNewPrice(t *testing.T) {
	valid := map[string]string{
		"0.01":          "0.01",
		"12.5":          "12.50",
		"12.500":        "12.50",
		"1e3":           "1000.00",
		"9999999999.99": "9999999999.99",
	}
	for in, want := range valid {
		price, err := domain.NewPrice(decimal.RequireFromString(in))
		if err != nil || price.String() != want {
			t.Errorf("NewPrice(%s) = %s, %v; want %s", in, price, err, want)
		}
	}

	// The last two must be rejected without expanding the exponent, which would take seconds.
	for _, in := range []string{"0", "-1", "0.001", "0.004", "12.505", "10000000000", "99999999999", "1e10000000", "1e-10000000"} {
		start := time.Now()
		if _, err := domain.NewPrice(decimal.RequireFromString(in)); !errors.Is(err, domain.ErrBookPriceInvalid) {
			t.Errorf("NewPrice(%s) err = %v, want ErrBookPriceInvalid", in, err)
		}
		if took := time.Since(start); took > 100*time.Millisecond {
			t.Errorf("NewPrice(%s) took %v", in, took)
		}
	}
}
