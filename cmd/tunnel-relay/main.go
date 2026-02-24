package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/Roh-Bot/tunnel-relay/internal/api"
	"github.com/Roh-Bot/tunnel-relay/pkg/appcontext"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	appCtx := appcontext.NewApplicationContext(ctx)

	server := api.NewServer(appCtx)

	appCtx.Go(server.Run)
	log.Println("Application started on :8000")
	appCtx.WaitForShutdown()

	log.Println("Goodbye")
}
