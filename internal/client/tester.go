package client

import (
	"crypto/tls"
	"fmt"
	"net"
	"strings"
	"time"
)

// TestResult contains the result of a port test
type TestResult struct {
	Host       string
	Port       string
	Open       bool
	Error      error
	Duration   time.Duration
	Payload    []byte
	ShowBanner bool
}

// TestPort performs a quick connectivity check on the specified host and port
func TestPort(host, port string, timeout time.Duration, useTLS bool, tlsConfig *tls.Config, grabBanner bool) TestResult {
	start := time.Now()
	address := net.JoinHostPort(host, port)

	result := TestResult{
		Host:       host,
		Port:       port,
		ShowBanner: grabBanner,
	}

	var conn net.Conn
	var err error

	if useTLS {
		dialer := &net.Dialer{
			Timeout: timeout,
		}
		conn, err = tls.DialWithDialer(dialer, "tcp", address, tlsConfig)
	} else {
		conn, err = net.DialTimeout("tcp", address, timeout)
	}

	result.Duration = time.Since(start)

	if err != nil {
		result.Open = false
		result.Error = err
		return result
	}

	result.Open = true

	// Try to read initial payload from the server only if banner grabbing is enabled
	if grabBanner {
		// Set a short read deadline to avoid blocking
		_ = conn.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
		buf := make([]byte, 4096)
		n, _ := conn.Read(buf)
		if n > 0 {
			result.Payload = buf[:n]
		}
	}

	_ = conn.Close()

	return result
}

// String returns a human-readable string representation of the test result
func (r TestResult) String() string {
	if r.Open {
		msg := fmt.Sprintf("Port %s on %s is open (response time: %v)", r.Port, r.Host, r.Duration)
		if r.ShowBanner && len(r.Payload) > 0 {
			// Clean up the payload for display
			payload := string(r.Payload)
			payload = strings.TrimSpace(payload)

			// Truncate if too long
			maxLen := 200
			if len(payload) > maxLen {
				payload = payload[:maxLen] + "..."
			}

			// Make non-printable characters visible
			payload = strings.Map(func(r rune) rune {
				if r < 32 && r != '\n' && r != '\r' && r != '\t' {
					return '.'
				}
				return r
			}, payload)

			msg += fmt.Sprintf("\nInitial payload: %q", payload)
		}
		return msg
	}
	return fmt.Sprintf("Port %s on %s is closed or unreachable: %v", r.Port, r.Host, r.Error)
}
