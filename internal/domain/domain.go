package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	CabinEconomy = "ECONOMY"
	TripOneWay   = "ONE_WAY"

	SourceAirline = "AIRLINE_DIRECT"
	SourceOTA     = "OTA"

	StatusPending  = "PENDING"
	StatusAccepted = "ACCEPTED"
	StatusRejected = "REJECTED"
	StatusReview   = "REVIEW"

	LeadOfficial     = "OFFICIAL"
	LeadSupplemental = "SUPPLEMENTAL"

	MarketDomestic      = "DOMESTIC"
	MarketInternational = "INTERNATIONAL"

	CodeDomestic      = "AAPI-D"
	CodeInternational = "AAPI-I"
	CodeAirline       = "AAPI-AIR"
	CodeOTA           = "AAPI-OTA"
	CodeSpread        = "AAPI-SPREAD"
	CodeMonthly       = "AAPI-M"

	FreqDaily   = "DAILY"
	FreqWeekly  = "WEEKLY"
	FreqMonthly = "MONTHLY"

	QualityOK             = "OK"
	QualityLowCoverage    = "LOW_COVERAGE"
	QualityBaseIncomplete = "BASE_INCOMPLETE"

	CurrencyINR = "INR"
)

// IST is Asia/Kolkata without depending on tzdata being installed.
var IST = time.FixedZone("IST", 5*3600+30*60)

type Source struct {
	ID          uuid.UUID
	Code        string
	DisplayName string
	Class       string
	AdapterKey  string
}

type Route struct {
	ID         uuid.UUID
	Origin     string
	Dest       string
	Market     string
	Passengers int64
}

type Cell struct {
	ID              uuid.UUID
	SampleVersionID uuid.UUID
	RouteID         uuid.UUID
	SourceID        uuid.UUID
	Origin          string
	Dest            string
	Market          string
	SourceCode      string
	SourceClass     string
	LeadDays        int
	LeadPolicy      string
	DOW             int // Monday=0 … Sunday=6
	Cabin           string
	TripType        string
	RequireDirect   bool
}

type Quote struct {
	ID             uuid.UUID
	CellID         uuid.UUID
	CollectedAt    time.Time
	CollectionDate time.Time // IST midnight
	DepartureDate  time.Time
	AirlineIATA    string
	FlightKey      string
	IsDirect       bool
	Currency       string
	BaseFare       float64
	Taxes          float64
	FuelSurcharge  float64
	AirportFees    float64
	ConvFee        float64
	AllInCPI       float64
	AllInConsumer  float64
	FareBrand      string
	Status         string
}

type Weight struct {
	RouteID    uuid.UUID
	Year       int
	Passengers int64
	Share      float64
	Market     string
}

func CivilDate(t time.Time) time.Time {
	y, m, d := t.In(IST).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, IST)
}

func ParseDate(s string) (time.Time, error) {
	t, err := time.ParseInLocation("2006-01-02", s, IST)
	if err != nil {
		return time.Time{}, err
	}
	return t, nil
}

func FormatDate(t time.Time) string {
	return CivilDate(t).Format("2006-01-02")
}

func AddDays(t time.Time, n int) time.Time {
	return CivilDate(t).AddDate(0, 0, n)
}

func DaysBetween(a, b time.Time) int {
	a, b = CivilDate(a), CivilDate(b)
	return int(b.Sub(a).Hours() / 24)
}
