package currencymonitor

type NBPTable struct {
	EffectiveDate string    `json:"effectiveDate"`
	Rates         []NBPRate `json:"rates"`
}

type NBPRate struct {
	Currency string  `json:"currency"`
	Code     string  `json:"code"`
	Mid      float64 `json:"mid"`
}

const nbpUrl = "https://api.nbp.pl/api/exchangerates/tables/A?format=json"
