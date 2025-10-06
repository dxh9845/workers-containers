package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/dxh9845/workers-containers/internal/config"
	"github.com/dxh9845/workers-containers/internal/rpc"
	"github.com/dxh9845/workers-containers/proto/gen/proto/greet/v1/greetv1connect"
)

func main() {
	ctx := context.Background()
	cfg := new(config.Config)
	err := config.ParseConfig(cfg)
	if err != nil {
		slog.ErrorContext(ctx, "failed to parse config", slog.String("err", err.Error()))
		os.Exit(1)
	}

	slog.InfoContext(ctx, "parsed config", slog.Any("cfg", cfg))

	greeter := &rpc.GreetServer{}
	mux := http.NewServeMux()
	path, handler := greetv1connect.NewGreetServiceHandler(greeter)
	mux.Handle(path, handler)
	p := new(http.Protocols)
	p.SetHTTP1(true)
	// Use h2c so we can serve HTTP/2 without TLS.
	p.SetUnencryptedHTTP2(true)
	s := http.Server{
		Addr:      cfg.Http.Addr,
		Handler:   mux,
		Protocols: p,
	}

	slog.InfoContext(ctx, path)
	s.ListenAndServe()
}
