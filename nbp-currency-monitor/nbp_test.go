package nbpcurrencymonitor

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFetchRates_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test against live NBP API")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client := NewNBPClient()

	rates, date, err := client.FetchRates(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(rates) == 0 {
		t.Fatal("NBP returned no rates")
	}
	if date == "" {
		t.Fatal("NBP returned an empty effective date")
	}
	if _, ok := rates["USD"]; !ok {
		t.Error("expected USD rate to be present in response")
	}

	t.Logf("Effective date: %s; number of rates: %d", date, len(rates))
	// t.Logf("Wszystkie kursy: %+v", rates)
}

func TestFetchRates_Unit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`[{
			"effectiveDate": "2026-12-14",
			"rates": [
				{"currency": "euro", "code": "EUR", "mid": 4.2650},
				{"currency": "dolar amerykański", "code": "USD", "mid": 4.1325}
			]
		}]`))
	}))
	defer srv.Close()

	client := &NBPClient{baseURL: srv.URL, httpClient: srv.Client()}

	rates, date, err := client.FetchRates(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if date != "2026-12-14" {
		t.Errorf("expected effective date 2026-12-14, got %s", date)
	}
	if len(rates) != 2 {
		t.Fatalf("expected 2 rates, got %d", len(rates))
	}
	if rates["EUR"].Mid != 4.2650 {
		t.Errorf("expected EUR rate 4.2650, got %v", rates["EUR"].Mid)
	}
}
