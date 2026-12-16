package nbpcurrencymonitor

import "testing"

func TestRateCacheGet(t *testing.T) {
	cache := NewRateCache()
	cache.ReplaceAll(map[string]NBPRate{
		"USD": {
			Currency: "dolar amerykański",
			Code:     "USD",
			Mid:      4.12,
		},
	}, "2026-12-14")

	tests := []struct {
		name      string
		code      string
		wantFound bool
	}{
		{name: "uppercase code", code: "USD", wantFound: true},
		{name: "lowercase code", code: "usd", wantFound: true},
		{name: "unknown code", code: "XXX", wantFound: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rate, found := cache.Get(tt.code)
			if found != tt.wantFound {
				t.Fatalf("Get(%q) found = %t, want %t", tt.code, found, tt.wantFound)
			}
			if found && rate.Code != "USD" {
				t.Errorf("Get(%q) returned code %q, want USD", tt.code, rate.Code)
			}
		})
	}
}

func TestRateCacheGetAll(t *testing.T) {
	cache := NewRateCache()
	cache.ReplaceAll(map[string]NBPRate{
		"EUR": {Currency: "euro", Code: "EUR", Mid: 4.27},
		"USD": {Currency: "dolar amerykański", Code: "USD", Mid: 4.12},
	}, "2026-12-14")

	rates, date := cache.GetAll()
	if date != "2026-12-14" {
		t.Errorf("GetAll() date = %q, want 2026-12-14", date)
	}
	if len(rates) != 2 {
		t.Fatalf("GetAll() returned %d rates, want 2", len(rates))
	}

	rateByCode := make(map[string]NBPRate, len(rates))
	for _, rate := range rates {
		rateByCode[rate.Code] = rate
	}
	if got := rateByCode["EUR"].Mid; got != 4.27 {
		t.Errorf("EUR mid = %v, want 4.27", got)
	}
	if got := rateByCode["USD"].Mid; got != 4.12 {
		t.Errorf("USD mid = %v, want 4.12", got)
	}

	// Changes to the returned slice should not change the cache.
	rates[0].Mid = 0
	if got, _ := cache.Get(rates[0].Code); got.Mid == 0 {
		t.Errorf("changing GetAll() result changed the cached %s rate", rates[0].Code)
	}
}
