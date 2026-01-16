package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
	"gopkg.in/yaml.v3"

	bpconfv1 "github.com/user/bp-confs/proto/bpconf/v1"
	"github.com/user/bp-confs/internal/sidecar"
	"github.com/user/bp-confs/internal/types"
)

func main() {
	configPath := flag.String("config", "configs/sidecar.yaml", "path to config file")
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

	borClient, err := sidecar.NewBorClient(cfg.Bor)
	if err != nil {
		log.Fatalf("failed to create Bor client: %v", err)
	}
	defer borClient.Close()

	srv := sidecar.NewServer(borClient, cfg.Benchmark)

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	bpconfv1.RegisterBpconfSidecarServer(grpcServer, srv)

	_, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigCh
		log.Println("shutting down...")
		grpcServer.GracefulStop()
		cancel()
	}()

	log.Printf("sidecar listening on %s", addr)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

func loadConfig(path string) (*types.SidecarAppConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg types.SidecarAppConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
