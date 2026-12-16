package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"omnix/internal/caagent"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "init" {
		fs := flag.NewFlagSet("init", flag.ExitOnError)
		key := fs.String("key", "ca_signer", "output private key path (public key gets .pub)")
		_ = fs.Parse(os.Args[2:])
		if err := caagent.GenerateSignerKey(*key, *key+".pub"); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	_ = fs.Parse(os.Args[1:])
	cfg, err := caagent.ConfigFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	w, err := caagent.NewWorker(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	fmt.Fprintf(os.Stderr, "ca-agent: polling %s\n", cfg.BaseURL)
	if err := w.Run(ctx); err != nil && err != context.Canceled {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
