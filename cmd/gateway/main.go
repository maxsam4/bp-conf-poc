package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"gopkg.in/yaml.v3"

	"github.com/user/bp-confs/internal/gateway"
	"github.com/user/bp-confs/internal/types"
)

func main() {
	configPath := flag.String("config", "configs/gateway.yaml", "path to config file")
	benchmark := flag.Bool("benchmark", false, "enable benchmark mode")
	flag.Parse()

	cfg, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Override benchmark from flag or env
	if *benchmark || os.Getenv("BENCHMARK_MODE") == "true" {
		cfg.Benchmark.Enabled = true
	}

	pool, err := gateway.NewSidecarPool(cfg.Sidecars)
	if err != nil {
		log.Fatalf("failed to create sidecar pool: %v", err)
	}
	defer pool.Close()

	srv := gateway.NewGatewayServer(*cfg, pool)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigCh
		log.Println("shutting down...")
		srv.Shutdown(ctx)
		cancel()
	}()

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	log.Printf("gateway listening on %s", addr)
	if err := srv.Start(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func loadConfig(path string) (*types.GatewayConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg types.GatewayConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
