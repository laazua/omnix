package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"omnix/internal/caagent"
)

func usage() {
	fmt.Fprintln(os.Stderr, `Usage: ca-agent <command> [options]

Commands:
  serve               Poll Omnix for SSH CA sign requests (default)
  init                Generate SSH CA signer key pair
  init-root           Generate root CA certificate
  issue-intermediate  Issue intermediate CA certificate
  issue-client        Issue client certificate
  issue-server        Issue server certificate
  verify              Verify certificate chain
  help                Show this help

Use "ca-agent <command> -h" for command options.`)
}

func main() {
	if len(os.Args) < 2 {
		serve(os.Args[1:])
		return
	}
	switch os.Args[1] {
	case "help", "-h", "--help":
		usage()
		os.Exit(0)
	case "init":
		fs := flag.NewFlagSet("init", flag.ExitOnError)
		key := fs.String("key", "ca_signer", "output private key path (public key gets .pub)")
		_ = fs.Parse(os.Args[2:])
		if err := caagent.GenerateSignerKey(*key, *key+".pub"); err != nil {
			fatal(err)
		}
	case "init-root":
		fs := flag.NewFlagSet("init-root", flag.ExitOnError)
		cert := fs.String("cert", "root-ca.crt", "output cert path")
		key := fs.String("key", "root-ca.key", "output key path")
		cn := fs.String("cn", "omnix-root-ca", "common name")
		days := fs.Int("days", 3650, "validity days")
		_ = fs.Parse(os.Args[2:])
		if err := caagent.InitRootCA(*cert, *key, caagent.PKICertOptions{CommonName: *cn, Days: *days}); err != nil {
			fatal(err)
		}
		fmt.Println("root ca generated")
	case "issue-intermediate":
		fs := flag.NewFlagSet("issue-intermediate", flag.ExitOnError)
		rootCert := fs.String("root-cert", "root-ca.crt", "root cert")
		rootKey := fs.String("root-key", "root-ca.key", "root key")
		cert := fs.String("cert", "intermediate-ca.crt", "output cert")
		key := fs.String("key", "intermediate-ca.key", "output key")
		cn := fs.String("cn", "omnix-intermediate-ca", "common name")
		days := fs.Int("days", 1825, "validity days")
		_ = fs.Parse(os.Args[2:])
		if err := caagent.IssueIntermediateCA(*rootCert, *rootKey, *cert, *key, caagent.PKICertOptions{CommonName: *cn, Days: *days}); err != nil {
			fatal(err)
		}
		fmt.Println("intermediate ca generated")
	case "issue-client":
		fs := flag.NewFlagSet("issue-client", flag.ExitOnError)
		caCert := fs.String("ca-cert", "intermediate-ca.crt", "issuer cert")
		caKey := fs.String("ca-key", "intermediate-ca.key", "issuer key")
		cert := fs.String("cert", "client.crt", "output cert")
		key := fs.String("key", "client.key", "output key")
		cn := fs.String("cn", "", "common name (required)")
		days := fs.Int("days", 365, "validity days")
		dns := fs.String("dns", "", "comma-separated DNS names")
		ips := fs.String("ips", "", "comma-separated IPs")
		_ = fs.Parse(os.Args[2:])
		opts := caagent.PKICertOptions{CommonName: *cn, Days: *days, DNSNames: caagent.ParseCSV(*dns)}
		for _, s := range caagent.ParseCSV(*ips) {
			if ip := net.ParseIP(s); ip != nil {
				opts.IPs = append(opts.IPs, ip)
			}
		}
		if err := caagent.IssueClientCert(*caCert, *caKey, *cert, *key, opts); err != nil {
			fatal(err)
		}
		fmt.Println("client cert generated")
	case "issue-server":
		fs := flag.NewFlagSet("issue-server", flag.ExitOnError)
		caCert := fs.String("ca-cert", "intermediate-ca.crt", "issuer cert")
		caKey := fs.String("ca-key", "intermediate-ca.key", "issuer key")
		cert := fs.String("cert", "server.crt", "output cert")
		key := fs.String("key", "server.key", "output key")
		cn := fs.String("cn", "", "common name (required)")
		days := fs.Int("days", 365, "validity days")
		dns := fs.String("dns", "", "comma-separated DNS names")
		ips := fs.String("ips", "", "comma-separated IPs")
		_ = fs.Parse(os.Args[2:])
		opts := caagent.PKICertOptions{CommonName: *cn, Days: *days, DNSNames: caagent.ParseCSV(*dns), Server: true}
		for _, s := range caagent.ParseCSV(*ips) {
			if ip := net.ParseIP(s); ip != nil {
				opts.IPs = append(opts.IPs, ip)
			}
		}
		if err := caagent.IssueClientCert(*caCert, *caKey, *cert, *key, opts); err != nil {
			fatal(err)
		}
		fmt.Println("server cert generated")
	case "verify":
		fs := flag.NewFlagSet("verify", flag.ExitOnError)
		caCert := fs.String("ca-cert", "root-ca.crt", "ca cert")
		cert := fs.String("cert", "", "cert to verify (required)")
		_ = fs.Parse(os.Args[2:])
		if *cert == "" {
			fatal(fmt.Errorf("cert required"))
		}
		if err := caagent.VerifyCertChain(*caCert, *cert); err != nil {
			fatal(err)
		}
	case "serve":
		serve(os.Args[2:])
	default:
		// backward compat: treat as serve flags
		serve(os.Args[1:])
	}
}

func serve(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	_ = fs.Parse(args)
	cfg, err := caagent.ConfigFromEnv()
	if err != nil {
		fatal(err)
	}
	w, err := caagent.NewWorker(cfg)
	if err != nil {
		fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	fmt.Fprintf(os.Stderr, "ca-agent: polling %s\n", cfg.BaseURL)
	if err := w.Run(ctx); err != nil && err != context.Canceled {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
