package normaliser

import (
	"fmt"
	"math"

	"github.com/AgnibhaRay/IAPI/internal/domain"
)

const identityTol = 0.05

func Round2(x float64) float64 {
	return math.Round(x*100) / 100
}

// Apply fills all_in_cpi (excludes OTA fee) and all_in_consumer.
func Apply(q *domain.Quote) error {
	q.AllInCPI = Round2(q.BaseFare + q.Taxes + q.FuelSurcharge + q.AirportFees)
	q.AllInConsumer = Round2(q.AllInCPI + q.ConvFee)
	if math.Abs((q.AllInCPI+q.ConvFee)-q.AllInConsumer) > identityTol {
		return fmt.Errorf("PARSE_FAIL: cpi+fee != consumer")
	}
	if q.Currency == "" {
		q.Currency = domain.CurrencyINR
	}
	if q.Currency != domain.CurrencyINR {
		return fmt.Errorf("CURRENCY")
	}
	if q.AllInCPI <= 0 {
		return fmt.Errorf("PARSE_FAIL")
	}
	return nil
}
