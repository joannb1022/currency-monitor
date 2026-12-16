package nbpcurrencymonitor

import (
	"context"
	"log"
	"time"
)

func StartWorker(ctx context.Context, cache *RateCache, client *NBPClient, interval time.Duration) {
	refresh(ctx, cache, client)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Printf("Worker stopped: context ended")
			return

		case <-ticker.C:
			refresh(ctx, cache, client)
		}
	}

}

func refresh(parentCtx context.Context, cache *RateCache, client *NBPClient) {
	// new context for requests to the client with hosrt timeout - but it's connected to the main context (so that if it stops, this ctx cancels too)
	reqCtx, cancel := context.WithTimeout(parentCtx, 10*time.Second)
	defer cancel() // remember about cancel!

	rates, date, err := client.FetchRates(reqCtx)
	if err != nil {
		log.Printf("Failed to refresh rates from NBP: %v", err)
		return
	}

	cache.ReplaceAll(rates, date)
	log.Printf("Updated %d rates (date: %s)", len(rates), date)
}
