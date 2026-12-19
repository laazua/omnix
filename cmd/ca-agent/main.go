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
  help                Show help for a command

Use "ca-agent help <command>" or "ca-agent <command> -h" for command options.`)
}

func printCommandHelp(name string) bool {
	help, ok := commandHelp[name]
	if !ok {
		return false
	}
	fmt.Fprintln(os.Stderr, help)
	return true
}

var commandHelp = map[string]string{
	"serve": `Usage: ca-agent serve

Poll Omnix for SSH CA sign requests (default).

Options:
  (none; configured by environment variables)

Example:
  CA_AGENT_BASE_URL=https://omnix.example.com ca-agent serve`,
	"init": `Usage: ca-agent init [options]

Generate SSH CA signer key pair.

Options:
  -key string   output private key path (public key gets .pub) (default "ca_signer")

Example:
  ca-agent init -key ./ca_signer`,
	"init-root": `Usage: ca-agent init-root [options]

Generate a root CA certificate and private key.

Options:
  -cert string   output cert path (default "root-ca.crt")
  -key string    output key path (default "root-ca.key")
  -cn string     common name (default "omnix-root-ca")
  -days int      validity days (default 3650)

Example:
  ca-agent init-root -cert root-ca.crt -key root-ca.key -cn omnix-root-ca`,
	"issue-intermediate": `Usage: ca-agent issue-intermediate [options]

Issue an intermediate CA certificate signed by a root CA.

Options:
  -root-cert string   root cert (default "root-ca.crt")
  -root-key string    root key (default "root-ca.key")
  -cert string        output cert (default "intermediate-ca.crt")
  -key string         output key (default "intermediate-ca.key")
  -cn string          common name (default "omnix-intermediate-ca")
  -days int           validity days (default 1825)

Example:
  ca-agent issue-intermediate -root-cert root-ca.crt -root-key root-ca.key -cert inter.crt -key inter.key`,
	"issue-client": `Usage: ca-agent issue-client [options]

Issue a client certificate signed by a CA.

Options:
  -ca-cert string   issuer cert (default "intermediate-ca.crt")
  -ca-key string    issuer key (default "intermediate-ca.key")
  -cert string      output cert (default "client.crt")
  -key string       output key (default "client.key")
  -cn string        common name (required)
  -days int         validity days (default 365)
  -dns string       comma-separated DNS names
  -ips string       comma-separated IPs

Example:
  ca-agent issue-client -ca-cert inter.crt -ca-key inter.key -cn agent-01 -cert client.crt -key client.key`,
	"issue-server": `Usage: ca-agent issue-server [options]

Issue a server certificate signed by a CA.

Options:
  -ca-cert string   issuer cert (default "intermediate-ca.crt")
  -ca-key string    issuer key (default "intermediate-ca.key")
  -cert string      output cert (default "server.crt")
  -key string       output key (default "server.key")
  -cn string        common name (required)
  -days int         validity days (default 365)
  -dns string       comma-separated DNS names
  -ips string       comma-separated IPs

Example:
  ca-agent issue-server -ca-cert inter.crt -ca-key inter.key -cn omnix.local -dns omnix.local -cert server.crt -key server.key`,
	"verify": `Usage: ca-agent verify [options]

Verify a certificate against a CA certificate.

Options:
  -ca-cert string   ca cert (default "root-ca.crt")
  -cert string      cert to verify (required)

Example:
  ca-agent verify -ca-cert root-ca.crt -cert client.crt`,
}

func bindUsage(fs *flag.FlagSet, name string) {
	fs.Usage = func() {
		if !printCommandHelp(name) {
			_ = fs.Output()
		}
	}
}

func main() {
	if len(os.Args) < 2 {
		serve(os.Args[1:])
		return
	}
	switch os.Args[1] {
	case "help", "-h", "--help":
		if len(os.Args) > 2 && printCommandHelp(os.Args[2]) {
			os.Exit(0)
		}
		usage()
		os.Exit(0)
	case "init":
		fs := flag.NewFlagSet("init", flag.ExitOnError)
		bindUsage(fs, "init")
		key := fs.String("key", "ca_signer", "output private key path (public key gets .pub)")
		_ = fs.Parse(os.Args[2:])
		if err := caagent.GenerateSignerKey(*key, *key+".pub"); err != nil {
			fatal(err)
		}
	case "init-root":
		fs := flag.NewFlagSet("init-root", flag.ExitOnError)
		bindUsage(fs, "init-root")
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
		bindUsage(fs, "issue-intermediate")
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
		bindUsage(fs, "issue-client")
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
		bindUsage(fs, "issue-server")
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
		bindUsage(fs, "verify")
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
	bindUsage(fs, "serve")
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
