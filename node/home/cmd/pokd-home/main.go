package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	pokd "github.com/pokd/pokd/sdk/go"

	homenode "github.com/pokd/pokd/node/home"
)

func main() {
	configPath := flag.String("config", "home-node.json", "path to home node config")
	flag.Parse()

	cfg, err := homenode.LoadConfig(*configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	cli := &homenode.PokddCLI{
		Path: cfg.CLIPath, Home: cfg.ChainHome, ChainID: cfg.ChainID,
		Node: cfg.Node, Account: cfg.Account, Keyring: cfg.Keyring,
		Fees: cfg.Fees, Gas: cfg.Gas, FeeGranter: cfg.FeeGranter,
	}
	health := homenode.RPCHealth{Client: pokd.NewClient(cfg.RPCURL)}
	service := homenode.NewNodeService(cfg, health, cli)

	if cfg.RegisterOnStart {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		result, err := service.EnsureRegistered(ctx)
		cancel()
		if err != nil {
			fmt.Fprintln(os.Stderr, "home node: registration:", err)
			os.Exit(1)
		}
		fmt.Println("home node: registration:", result)
	}

	server := &http.Server{
		Addr:              cfg.Listen,
		Handler:           service.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	go func() {
		fmt.Printf("POKD home node daemon listening on %s (node %s)\n", cfg.Listen, cfg.NodeID)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "shutdown:", err)
	}
}
