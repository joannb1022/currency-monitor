# Currency Monitor

Program w Go udostępniający kursy walut z API Narodowego Banku Polskiego.

## Źródło danych

Strona NBP: `GET https://nbp.pl`.

Do pobrania aktualnej tabeli A w JSON używamy API NBP: [GET https://api.nbp.pl/api/exchangerates/tables/A/?format=json](https://api.nbp.pl/api/exchangerates/tables/A/?format=json). Strona `nbp.pl` jest stroną główną; dane tabeli w formacie JSON zwraca adres API `api.nbp.pl`.

Tabela A zawiera średnie kursy (`mid`). API zwraca odpowiedź jako tablicę JSON, nawet gdy pobierana jest tylko najnowsza tabela.

## Struktury odpowiedzi

Struktury Go odpowiadają polom używanym przez ten projekt:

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

Odpowiedź tabeli dekodujemy do `[]NBPTable`. `EffectiveDate` jest datą publikacji tabeli, a każdy element `Rates` opisuje walutę i jej kurs średni.

Dokumentacja API: [NBP Web API](https://api.nbp.pl/).
