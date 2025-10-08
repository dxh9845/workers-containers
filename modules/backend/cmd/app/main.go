package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/dxh9845/workers-containers/backend/internal/config"
	"github.com/dxh9845/workers-containers/backend/internal/rpc"
	"github.com/dxh9845/workers-containers/backend/proto/gen/proto/greet/v1/greetv1connect"
	"golang.org/x/sync/errgroup"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	logger := slog.New(
		slog.NewJSONHandler(os.Stdout, nil),
	)
	cfg := new(config.Config)
	err := config.ParseConfig(cfg)
	if err != nil {
		logger.ErrorContext(ctx, "failed to parse config", slog.String("err", err.Error()))
		os.Exit(1)
	}

	logger.InfoContext(ctx, "parsed config", slog.Any("cfg", cfg))

	greeter := &rpc.GreetServer{}
	mux := http.NewServeMux()
	path, handler := greetv1connect.NewGreetServiceHandler(greeter)
	mux.Handle(path, handler)
	p := new(http.Protocols)
	p.SetHTTP1(true)
	// Use h2c so we can serve HTTP/2 without TLS.
	p.SetUnencryptedHTTP2(true)
	httpServer := http.Server{
		Addr:      cfg.Http.Addr,
		Handler:   mux,
		Protocols: p,
		BaseContext: func(l net.Listener) context.Context {
			return ctx
		},
	}

	eg, errCtx := errgroup.WithContext(ctx)

	eg.Go(
		func() error {
			logger.InfoContext(ctx, "Starting server listener", slog.String("addr", cfg.Http.Addr))
			err := httpServer.ListenAndServe()
			if err != nil && !errors.Is(err, http.ErrServerClosed) {
				return fmt.Errorf("failure during server lifecycle: %w", err)
			}
			return nil
		},
	)

	eg.Go(
		func() error {
			<-errCtx.Done()
			logger.Info("received shutdown request - shutting down server", slog.String("ctxErr", errCtx.Err().Error()))
			return httpServer.Shutdown(context.Background())
		},
	)

	err = eg.Wait()
	if err != nil {
		logger.ErrorContext(ctx, "return from errgroup", slog.Any("err", err))
	}

	logger.InfoContext(ctx, "gracefullly shutdown")

}
