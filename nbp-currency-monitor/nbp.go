package nbpcurrencymonitor

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type NBPTable struct {
	EffectiveDate string    `json:"effectiveDate"`
	Rates         []NBPRate `json:"rates"`
}

type NBPRate struct {
	Currency string  `json:"currency"`
	Code     string  `json:"code"`
	Mid      float64 `json:"mid"`
}

type NBPClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewNBPClient() *NBPClient {
	return &NBPClient{
		baseURL:    "https://api.nbp.pl/api/exchangerates/tables/A/?format=json",
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *NBPClient) FetchRates(ctx context.Context) (map[string]NBPRate, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL, nil)
	if err != nil {
		return nil, "", err
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "nbp-currency-monitor/1.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("getting data from NBP: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("unexpected status in nbp response: %s", resp.Status)
	}

	var tables []NBPTable
	if err := json.NewDecoder(resp.Body).Decode(&tables); err != nil {
		return nil, "", err
	}

	if len(tables) == 0 {
		return nil, "", fmt.Errorf("empty table from NBP")
	}

	ratesMap := make(map[string]NBPRate, len(tables[0].Rates))
	for _, r := range tables[0].Rates {
		ratesMap[r.Code] = r
	}

	return ratesMap, tables[0].EffectiveDate, nil
}
