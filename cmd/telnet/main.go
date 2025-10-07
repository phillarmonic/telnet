package main

import (
	"crypto/tls"
	"fmt"
	"os"
	"time"

	"github.com/phillarmonic/telnet/internal/client"
	"github.com/phillarmonic/telnet/internal/ui"
	"github.com/spf13/pflag"
)

const (
	version = "1.0.0"

	// Exit codes
	exitSuccess       = 0
	exitGeneralError  = 1
	exitConnectFailed = 2
	exitTLSError      = 3
)

var (
	// Flags
	useTLS      bool
	testMode    bool
	grabBanner  bool
	timeout     time.Duration
	insecure    bool
	certFile    string
	keyFile     string
	showHelp    bool
	showVersion bool
)

func init() {
	pflag.BoolVarP(&useTLS, "tls", "s", false, "Use secure TELNETS (TLS) connection")
	pflag.BoolVarP(&testMode, "test", "t", false, "Port test mode (no persistent connection)")
	pflag.BoolVarP(&grabBanner, "banner", "b", false, "Grab and display initial payload/banner (with --test)")
	pflag.DurationVarP(&timeout, "timeout", "T", 10*time.Second, "Connection timeout")
	pflag.BoolVarP(&insecure, "insecure", "k", false, "Skip TLS certificate verification")
	pflag.StringVarP(&certFile, "cert", "c", "", "Path to TLS certificate file")
	pflag.StringVarP(&keyFile, "key", "K", "", "Path to TLS key file")
	pflag.BoolVarP(&showHelp, "help", "h", false, "Show help message")
	pflag.BoolVarP(&showVersion, "version", "v", false, "Show version information")

	pflag.Usage = func() {
		fmt.Fprintf(os.Stderr, `Telnet Client v%s

Usage:
  telnet [flags] <host> <port>

Flags:
`, version)
		pflag.PrintDefaults()
		fmt.Fprintf(os.Stderr, `
Examples:
  # Interactive telnet connection
  telnet example.com 23

  # Secure telnet connection
  telnet --tls secure.example.com 992

  # Port test mode
  telnet --test example.com 80

  # Port test with banner grabbing
  telnet --test --banner smtp.gmail.com 587

  # Port test with custom timeout
  telnet --test --timeout 3s 192.168.1.1 22

Exit Codes:
  0   Success (connection established and closed normally)
  1   General error (invalid arguments, etc.)
  2   Connection failed (host unreachable, port closed, timeout)
  3   TLS/SSL error
  130 Interrupted by user (Ctrl+C)
`)
	}
}

func main() {
	pflag.Parse()

	if showVersion {
		fmt.Printf("telnet version %s\n", version)
		os.Exit(exitSuccess)
	}

	if showHelp {
		pflag.Usage()
		os.Exit(exitSuccess)
	}

	// Validate arguments
	args := pflag.Args()
	if len(args) != 2 {
		ui.PrintError("Invalid arguments. Expected: telnet [flags] <host> <port>")
		pflag.Usage()
		os.Exit(exitGeneralError)
	}

	host := args[0]
	port := args[1]

	// Validate port
	if port == "" {
		ui.PrintError("Port cannot be empty")
		os.Exit(exitGeneralError)
	}

	// Setup TLS configuration if needed
	var tlsConfig *client.TLSConfig
	if useTLS {
		tlsConfig = &client.TLSConfig{
			Insecure: insecure,
			CertFile: certFile,
			KeyFile:  keyFile,
		}
	}

	// Port test mode
	if testMode {
		exitCode := runPortTest(host, port, tlsConfig)
		os.Exit(exitCode)
	}

	// Interactive mode
	exitCode := runInteractive(host, port, tlsConfig)
	os.Exit(exitCode)
}

func runPortTest(host, port string, tlsOpts *client.TLSConfig) int {
	if tlsOpts != nil {
		tlsConfig, err := client.NewTLSConfig(*tlsOpts)
		if err != nil {
			ui.PrintError("TLS configuration error: %v", err)
			return exitTLSError
		}
		result := client.TestPort(host, port, timeout, true, tlsConfig, grabBanner)
		ui.PrintInfo(result.String())

		if !result.Open {
			return exitConnectFailed
		}
		return exitSuccess
	}

	result := client.TestPort(host, port, timeout, false, nil, grabBanner)
	ui.PrintInfo(result.String())

	if !result.Open {
		return exitConnectFailed
	}

	return exitSuccess
}

func runInteractive(host, port string, tlsOpts *client.TLSConfig) int {
	// Configure TLS if needed
	var tlsConfig *tls.Config
	if tlsOpts != nil {
		cfg, err := client.NewTLSConfig(*tlsOpts)
		if err != nil {
			ui.PrintError("TLS configuration error: %v", err)
			return exitTLSError
		}
		tlsConfig = cfg
	}

	// Create client
	c := client.New(client.Config{
		Host:      host,
		Port:      port,
		Timeout:   timeout,
		UseTLS:    useTLS,
		TLSConfig: tlsConfig,
	})

	// Setup signal handling
	ui.SignalHandler(func() {
		_ = c.Close()
	})

	// Connect
	protocol := "telnet"
	if useTLS {
		protocol = "telnets"
	}
	ui.PrintInfo("Connecting to %s:%s via %s...", host, port, protocol)

	err := c.Connect()
	if err != nil {
		ui.PrintError("%v", err)
		if useTLS {
			return exitTLSError
		}
		return exitConnectFailed
	}

	ui.PrintSuccess("Connected to %s:%s", host, port)
	ui.PrintInfo("Type to send data. Press Ctrl+C to exit.\n")

	// Run interactive session
	err = c.Run(os.Stdin, os.Stdout)
	if err != nil {
		ui.PrintError("Session error: %v", err)
		_ = c.Close()
		return exitConnectFailed
	}

	// Clean close
	err = c.Close()
	if err != nil {
		ui.PrintError("Error closing connection: %v", err)
		return exitGeneralError
	}

	ui.PrintInfo("\nConnection closed")
	return exitSuccess
}
