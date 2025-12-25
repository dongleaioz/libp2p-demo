package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"libp2p-demo/pkg/p2p"

	"libp2p-demo/pkg/config"
)

func main() {
	// Flags
	mode := flag.String("mode", "coordinator", "Mode to run: 'coordinator' or 'worker'")
	configPath := flag.String("config", "node_config.json", "Path to config file")
	flag.Parse()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 1. Config Layer
	cfgMgr := config.NewManager(*configPath)
	cfg, err := cfgMgr.LoadOrInit()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 2. Initialize Node
	// Note: For Worker, we might want to use a random port (0) to avoid conflict if running on same machine,
	// but here we respect config. If you run 2 instances on same machine, use 2 diff config files.
	node, err := p2p.NewNode(ctx, cfg.PrivateKeyHex, cfg.ListenPort)
	if err != nil {
		log.Fatalf("Failed to create node: %v", err)
	}

	node.PrintInfo()

	// 3. Execution Strategy based on Mode
	switch *mode {
	case "coordinator":
		_ = p2p.NewWorkerManager(node)
		node.SetupRoutes()

    node.StartCoordinator()
	case "worker":
		node.SetupWorkerRoutes()
		if cfg.TargetAddr == "" {
			log.Fatal("Worker mode requires 'target_addr' in config.json")
		}
		go func() {
			if err := node.StartWorker(ctx, cfg.TargetAddr); err != nil {
				log.Printf("Worker stopped: %v", err)
				cancel() // Exit if worker fails
			}
		}()
	default:
		log.Fatalf("Unknown mode: %s", *mode)
	}

	// Graceful Shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	log.Println("Shutting down...")
	node.Host.Close()
}
