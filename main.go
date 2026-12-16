package main

import (
	"context"
	currencymonitor "currencymonitor/nbp-currency-monitor"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// 1. Główny kontekst aplikacji reagujący na Ctrl+C (SIGINT) lub SIGTERM
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 2. Utworzenie zależności (klient + cache)
	client := currencymonitor.NewNBPClient()
	cache := currencymonitor.NewRateCache()

	// 3. Uruchomienie workera w tle (osobna goroutine)
	go currencymonitor.StartWorker(ctx, cache, client, 5*time.Minute)

	// 4. Konfiguracja routera i endpointów HTTP
	mux := http.NewServeMux()

	mux.HandleFunc("GET /rates", func(w http.ResponseWriter, r *http.Request) {
		rates, effectiveDate := cache.GetAll()

		writeJSON(w, http.StatusOK, map[string]any{
			"effectiveDate": effectiveDate,
			"rates":         rates,
		})
	})

	mux.HandleFunc("GET /rates/{code}", func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("code")

		rate, found := cache.Get(code)
		if !found {
			writeJSON(w, http.StatusNotFound, map[string]string{
				"error": "currency not found",
			})
			return
		}

		writeJSON(w, http.StatusOK, rate)
	})

	// 5. Konfiguracja serwera z timeoutami
	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 6. Start serwera w osobnej goroutine, aby główny wątek mógł czekać na sygnał zamknięcia
	go func() {
		log.Println("Server listening on http://localhost:8080")
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// 7. Oczekiwanie na sygnał zamknięcia (Ctrl+C)
	<-ctx.Done()
	log.Println("Shutting down server...")

	// Dajemy serwerowi 5 sekund na dokończenie trwających zapytań HTTP
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited properly")
}

// writeJSON to funkcja pomocnicza ustawiająca nagłówek i kodująca odpowiedź do JSON-a.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Failed to encode JSON response: %v", err)
	}
}
