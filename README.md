# Currency Monitor

A Go application that serves currency exchange rates from the National Bank of Poland (NBP) API.

## Data source

NBP website: `GET https://nbp.pl`.

To retrieve the current Table A as JSON, use the NBP API: [GET https://api.nbp.pl/api/exchangerates/tables/A/?format=json](https://api.nbp.pl/api/exchangerates/tables/A/?format=json). The `nbp.pl` address is the NBP website; the `api.nbp.pl` address returns the exchange-rate data as JSON.

Table A contains average exchange rates (`mid`). The API returns a JSON array, even when requesting only the latest table.

## Response types

The Go types correspond to the fields used by this project:

```go
type NBPTable struct {
	EffectiveDate string    `json:"effectiveDate"`
	Rates         []NBPRate `json:"rates"`
}

type NBPRate struct {
	Currency string  `json:"currency"`
	Code     string  `json:"code"`
	Mid      float64 `json:"mid"`
}
```

The table response is decoded into `[]NBPTable`. `EffectiveDate` is the table's publication date, and each item in `Rates` describes a currency and its average exchange rate.

API documentation: [NBP Web API](https://api.nbp.pl/).
