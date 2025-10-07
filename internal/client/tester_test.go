package client

import (
	"testing"
	"time"
)

func TestTestPortInvalidHost(t *testing.T) {
	result := TestPort("invalid-host-that-does-not-exist-12345", "80", 1*time.Second, false, nil, false)

	if result.Open {
		t.Error("Expected port to be closed for invalid host")
	}

	if result.Error == nil {
		t.Error("Expected error for invalid host")
	}
}

func TestTestPortInvalidPort(t *testing.T) {
	result := TestPort("localhost", "99999", 1*time.Second, false, nil, false)

	if result.Open {
		t.Error("Expected port to be closed for invalid port")
	}

	if result.Error == nil {
		t.Error("Expected error for invalid port")
	}
}

func TestTestResultString(t *testing.T) {
	result := TestResult{
		Host:     "example.com",
		Port:     "80",
		Open:     true,
		Duration: 100 * time.Millisecond,
	}

	str := result.String()
	if str == "" {
		t.Error("Expected non-empty string representation")
	}

	if len(str) < 10 {
		t.Errorf("Expected longer string, got: %s", str)
	}
}
