package client

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
)

// TLSConfig holds TLS configuration options
type TLSConfig struct {
	Insecure bool
	CertFile string
	KeyFile  string
}

// NewTLSConfig creates a new TLS configuration based on the provided options
func NewTLSConfig(opts TLSConfig) (*tls.Config, error) {
	config := &tls.Config{
		InsecureSkipVerify: opts.Insecure,
	}

	// Load client certificates if provided
	if opts.CertFile != "" && opts.KeyFile != "" {
		cert, err := tls.LoadX509KeyPair(opts.CertFile, opts.KeyFile)
		if err != nil {
			return nil, fmt.Errorf("failed to load client certificate: %w", err)
		}
		config.Certificates = []tls.Certificate{cert}
	} else if opts.CertFile != "" || opts.KeyFile != "" {
		return nil, fmt.Errorf("both --cert and --key must be provided together")
	}

	// Load system root CAs unless insecure mode is enabled
	if !opts.Insecure {
		rootCAs, err := x509.SystemCertPool()
		if err != nil {
			// If system pool unavailable, create new pool
			rootCAs = x509.NewCertPool()
		}
		config.RootCAs = rootCAs
	}

	return config, nil
}
