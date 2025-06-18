package main

import (
	"SkincareChecker/internal/db"
	"SkincareChecker/internal/service"
	"context"
	_ "github.com/jackc/pgx/v5/stdlib"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {

	db.EstablishingDBConnection()

	//zapLogger := initLogger()

	engine := service.InitializeRoutes()
	ctx := initContext()

	log.Printf("App start...")

	service.Run(ctx, engine)

}

func initContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		interrupt := make(chan os.Signal, 1)
		signal.Notify(interrupt, syscall.SIGINT, syscall.SIGTERM)
		<-interrupt
		cancel()
	}()

	return ctx
}
