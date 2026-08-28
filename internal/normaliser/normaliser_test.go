package normaliser

import (
	"testing"

	"github.com/AgnibhaRay/IAPI/internal/domain"
)

func TestCPIExcludesConvFee(t *testing.T) {
	q := domain.Quote{
		BaseFare:      5000,
		Taxes:         800,
		FuelSurcharge: 200,
		AirportFees:   120,
		ConvFee:       299,
		Currency:      domain.CurrencyINR,
	}
	if err := Apply(&q); err != nil {
		t.Fatal(err)
	}
	if q.AllInCPI != 6120 {
		t.Fatalf("all_in_cpi=%v want 6120 (must exclude conv fee)", q.AllInCPI)
	}
	if q.AllInConsumer != 6419 {
		t.Fatalf("all_in_consumer=%v want 6419", q.AllInConsumer)
	}
}
