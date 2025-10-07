package client

import (
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"github.com/reiver/go-telnet"
)

// Client represents a telnet client
type Client struct {
	host      string
	port      string
	timeout   time.Duration
	useTLS    bool
	tlsConfig *tls.Config
	conn      *telnet.Conn
	done      chan struct{}
	mu        sync.Mutex
}

// Config holds client configuration
type Config struct {
	Host      string
	Port      string
	Timeout   time.Duration
	UseTLS    bool
	TLSConfig *tls.Config
}

// New creates a new telnet client with the given configuration
func New(config Config) *Client {
	return &Client{
		host:      config.Host,
		port:      config.Port,
		timeout:   config.Timeout,
		useTLS:    config.UseTLS,
		tlsConfig: config.TLSConfig,
		done:      make(chan struct{}),
	}
}

// Connect establishes a telnet connection
func (c *Client) Connect() error {
	address := net.JoinHostPort(c.host, c.port)

	var conn *telnet.Conn
	var err error

	if c.useTLS {
		conn, err = telnet.DialToTLS(address, c.tlsConfig)
	} else {
		conn, err = telnet.DialTo(address)
	}

	if err != nil {
		return fmt.Errorf("connection failed: %w", err)
	}

	c.conn = conn

	return nil
}

// Run starts the interactive telnet session
func (c *Client) Run(input io.Reader, output io.Writer) error {
	if c.conn == nil {
		return fmt.Errorf("not connected")
	}

	var wg sync.WaitGroup
	errChan := make(chan error, 2)

	// Goroutine to read from stdin and write to connection
	wg.Add(1)
	go func() {
		defer wg.Done()
		buf := make([]byte, 1024)
		for {
			select {
			case <-c.done:
				return
			default:
				n, err := input.Read(buf)
				if err != nil {
					if err != io.EOF {
						errChan <- fmt.Errorf("input read error: %w", err)
					}
					return
				}
				if n > 0 {
					_, err = c.conn.Write(buf[:n])
					if err != nil {
						errChan <- fmt.Errorf("connection write error: %w", err)
						return
					}
				}
			}
		}
	}()

	// Goroutine to read from connection and write to stdout
	wg.Add(1)
	go func() {
		defer wg.Done()
		buf := make([]byte, 1024)
		for {
			select {
			case <-c.done:
				return
			default:
				n, err := c.conn.Read(buf)
				if err != nil {
					if err != io.EOF {
						errChan <- fmt.Errorf("connection read error: %w", err)
					}
					return
				}
				if n > 0 {
					_, err = output.Write(buf[:n])
					if err != nil {
						errChan <- fmt.Errorf("output write error: %w", err)
						return
					}
				}
			}
		}
	}()

	// Wait for either an error or completion
	go func() {
		wg.Wait()
		close(errChan)
	}()

	// Return the first error if any
	for err := range errChan {
		if err != nil {
			return err
		}
	}

	return nil
}

// Close gracefully closes the connection
func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Signal goroutines to stop
	select {
	case <-c.done:
		// already closed
		return nil
	default:
		close(c.done)
	}

	if c.conn != nil {
		return c.conn.Close()
	}

	return nil
}
