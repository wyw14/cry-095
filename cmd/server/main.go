package main

import (
	"context"
	"errors"
	"github.com/wyw14/cry-095/internal/bootstrap"
	"github.com/wyw14/cry-095/internal/config"
	"go.uber.org/zap"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	app, err := bootstrap.New(ctx, cfg)
	if err != nil {
		panic(err)
	}
	defer app.Close()
	if err = app.Serve(ctx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		app.Log.Fatal("server stopped", zap.Error(err))
	}
}
