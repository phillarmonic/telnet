package client

import (
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	config := Config{
		Host:    "example.com",
		Port:    "23",
		Timeout: 10 * time.Second,
		UseTLS:  false,
	}

	c := New(config)

	if c == nil {
		t.Fatal("Expected non-nil client")
	}

	if c.host != config.Host {
		t.Errorf("Expected host %s, got %s", config.Host, c.host)
	}

	if c.port != config.Port {
		t.Errorf("Expected port %s, got %s", config.Port, c.port)
	}

	if c.timeout != config.Timeout {
		t.Errorf("Expected timeout %v, got %v", config.Timeout, c.timeout)
	}

	if c.useTLS != config.UseTLS {
		t.Errorf("Expected useTLS %v, got %v", config.UseTLS, c.useTLS)
	}
}

func TestClientCloseWithoutConnection(t *testing.T) {
	c := New(Config{
		Host:    "example.com",
		Port:    "23",
		Timeout: 10 * time.Second,
	})

	err := c.Close()
	if err != nil {
		t.Errorf("Expected no error when closing client without connection, got: %v", err)
	}
}

func TestClientRunWithoutConnection(t *testing.T) {
	c := New(Config{
		Host:    "example.com",
		Port:    "23",
		Timeout: 10 * time.Second,
	})

	err := c.Run(nil, nil)
	if err == nil {
		t.Error("Expected error when running client without connection")
	}
}
