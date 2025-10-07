package client

import (
	"crypto/tls"
	"testing"
)

func TestNewTLSConfig(t *testing.T) {
	tests := []struct {
		name      string
		opts      TLSConfig
		wantErr   bool
		checkFunc func(*tls.Config) bool
	}{
		{
			name: "default config",
			opts: TLSConfig{
				Insecure: false,
			},
			wantErr: false,
			checkFunc: func(cfg *tls.Config) bool {
				return !cfg.InsecureSkipVerify && cfg.RootCAs != nil
			},
		},
		{
			name: "insecure config",
			opts: TLSConfig{
				Insecure: true,
			},
			wantErr: false,
			checkFunc: func(cfg *tls.Config) bool {
				return cfg.InsecureSkipVerify
			},
		},
		{
			name: "cert without key",
			opts: TLSConfig{
				CertFile: "/path/to/cert.pem",
			},
			wantErr: true,
		},
		{
			name: "key without cert",
			opts: TLSConfig{
				KeyFile: "/path/to/key.pem",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := NewTLSConfig(tt.opts)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewTLSConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && tt.checkFunc != nil && !tt.checkFunc(cfg) {
				t.Errorf("NewTLSConfig() config check failed")
			}
		})
	}
}
