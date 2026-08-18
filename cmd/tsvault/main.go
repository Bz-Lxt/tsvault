// Package main is the thin command-line wrapper for tsvault. It parses flags,
// opens the engine, and serves HTTP until interrupted. All real logic lives in
// the library packages; this binary only wires them together.
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Bz-Lxt/tsvault/config"
	"github.com/Bz-Lxt/tsvault/engine"
	"github.com/Bz-Lxt/tsvault/httpapi"
)

func main() {
	var (
		dir  = flag.String("data", "data", "data directory")
		addr = flag.String("addr", ":8080", "listen address")
		web  = flag.String("web", "web", "static ui directory override (empty uses embed)")
	)
	flag.Parse()
	cfg, err := config.Normalize(config.FromEnv(config.Config{Dir: *dir, Addr: *addr, Web: *web}))
	if err != nil {
		log.Fatal(err)
	}
	v, err := engine.Open(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer v.Close()
	srv := httpapi.New(v, cfg.Addr, cfg.Web)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		_ = srv.Shutdown(context.Background())
	}()
	log.Printf("tsvault listen %s data=%s", cfg.Addr, cfg.Dir)
	if err := srv.ListenAndServe(); err != nil {
		log.Print(err)
	}
}
