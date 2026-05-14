// cmd/main.go
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/helium-mmm/SimpleNotes/backend/internal/app"
)

func main() {
	ctx, cancel := signalCtx()
	defer cancel()

	port := "8080"
	if p := os.Getenv("PORT"); p != "" {
		port = p
	}

	app := app.NewApp()

	log.Printf("starting server on :%s\n", port)
	if err := app.Run(ctx, port); err != nil {
		log.Fatal(err)
	}
}

func signalCtx() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-ch
		cancel()
	}()
	return ctx, cancel
}