package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-svelte-starter/internal/api"
	"go-svelte-starter/internal/auth"
	"go-svelte-starter/internal/webui"
)

var version = "dev"

func main() {
	var (
		listen    = flag.String("listen", "127.0.0.1:8080", "HTTP listen address")
		authToken = flag.String("auth-token", os.Getenv("APP_AUTH_TOKEN"), "optional bearer token (required for non-loopback binds)")
		showVer   = flag.Bool("version", false, "print version and exit")
	)
	flag.Parse()

	if *showVer {
		fmt.Println("go-svelte-starter", version)
		return
	}

	if !isLoopback(*listen) && *authToken == "" {
		slog.Error("refusing non-loopback bind without --auth-token or APP_AUTH_TOKEN", "listen", *listen)
		os.Exit(1)
	}

	apiSrv := api.New(version)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "version": version, "auth_required": *authToken != ""})
	})
	mux.Handle("/api/", auth.Middleware(*authToken, apiSrv.Routes()))
	mux.Handle("/", webui.Handler())

	srv := &http.Server{
		Addr:              *listen,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		slog.Info("listening", "addr", *listen, "version", version, "auth", *authToken != "")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}

func isLoopback(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
