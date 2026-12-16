package nbpcurrencymonitor

import (
	"strings"
	"sync"
)

type RateCache struct {
	mu            sync.RWMutex
	rates         map[string]NBPRate
	effectiveDate string
}

func NewRateCache() *RateCache {
	return &RateCache{
		rates: make(map[string]NBPRate),
	}
}

func (r *RateCache) ReplaceAll(rates map[string]NBPRate, date string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.rates = rates
	r.effectiveDate = date
}

func (r *RateCache) Get(code string) (NBPRate, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	rate, ok := r.rates[strings.ToUpper(code)]
	return rate, ok

}

func (r *RateCache) GetAll() ([]NBPRate, string) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var toReturn []NBPRate
	for _, val := range r.rates {
		toReturn = append(toReturn, val)
	}

	return toReturn, r.effectiveDate
}
