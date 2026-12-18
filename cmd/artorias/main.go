package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	artorias := os.Getenv("ARTORIAS_HTTP_ADDR")
	if artorias == "" {
		artorias = ":8080"
	}
	log.Printf("ARTORIAS starting, http_addr=%s", artorias)

	addrRmq := os.Getenv("ARTORIAS_RABBITMQ_ADDR")
	if addrRmq == "" {
		log.Fatal("ARTORIAS_RABBITMQ_ADDR is empty")
	}

	userRmq := os.Getenv("ARTORIAS_RABBITMQ_USER")
	if userRmq == "" {
		log.Fatal("ARTORIAS_RABBITMQ_USER is empty")
	}

	passRmq := os.Getenv("ARTORIAS_RABBITMQ_PASSWORD")
	if passRmq == "" {
		log.Fatal("ARTORIAS_RABBITMQ_PASSWORD is empty")
	}

	sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(context.Background(), "")
	if err != nil {
		log.Fatalf("ARTORIAS failed to connect to database: %v", err)
	}

	poolCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	pingErr := pool.Ping(poolCtx)
	cancel()

	if pingErr != nil {
		pool.Close()
		log.Fatalf("ARTORIAS failed to ping database: %v", pingErr)
	}

	defer pool.Close()
	log.Printf("ARTORIAS connected to PostgreSQL")

	brokerURL := url.URL{Scheme: "amqp", Host: addrRmq}
	rabbit, err := amqp.DialConfig(brokerURL.String(), amqp.Config{
		SASL: []amqp.Authentication{
			&amqp.PlainAuth{Username: userRmq, Password: passRmq},
		},
		Dial: amqp.DefaultDial(5 * time.Second),
	})
	if err != nil {
		pool.Close()
		log.Fatalf("ARTORIAS failed connect to RabbitMQ: %v", err)
	}

	defer func() {
		if err := rabbit.CloseDeadline(time.Now().Add(2 * time.Second)); err != nil {
			log.Printf("ARTORIAS RabbitMQ shutdown: %v", err)
		}
	}()

	log.Printf("ARTORIAS connected to RabbitMQ")

	mux := http.NewServeMux()
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if rabbit.IsClosed() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		pingErr := pool.Ping(ctx)

		if pingErr != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}

		w.WriteHeader(http.StatusOK)
	})
	srv := &http.Server{Addr: artorias, Handler: mux}

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("ARTORIAS HTTP server: %v", err)
		}

	case <-sigCtx.Done():
		log.Println("ARTORIAS received shutdown signal")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Fatalf("ARTORIAS HTTP server shutdown: %v", err)
		}
		log.Println("ARTORIAS stopped")
	}

}
