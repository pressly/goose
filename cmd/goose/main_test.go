package main

import (
	"strings"
	"testing"
)

func TestFirstNonEmpty(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected string
	}{
		{
			name:     "no values",
			input:    []string{},
			expected: "",
		},
		{
			name:     "all empty values",
			input:    []string{"", "", ""},
			expected: "",
		},
		{
			name:     "single non-empty value at start",
			input:    []string{"value", "", ""},
			expected: "value",
		},
		{
			name:     "single non-empty value in middle",
			input:    []string{"", "value", ""},
			expected: "value",
		},
		{
			name:     "single non-empty value at end",
			input:    []string{"", "", "value"},
			expected: "value",
		},
		{
			name:     "multiple non-empty values",
			input:    []string{"first", "second", "third"},
			expected: "first",
		},
		{
			name:     "mixed empty and non-empty values",
			input:    []string{"", "value1", "", "value2"},
			expected: "value1",
		},
		{
			name:     "only one value, empty",
			input:    []string{""},
			expected: "",
		},
		{
			name:     "only one value, non-empty",
			input:    []string{"value"},
			expected: "value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := firstNonEmpty(tt.input...)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestValidateTLSOptions(t *testing.T) {
	tests := []struct {
		name                        string
		driver, certfile, cert, key string
		wantErr                     string
	}{
		{name: "no flags", driver: "postgres"},
		{name: "mysql ca only", driver: "mysql", certfile: "ca.pem"},
		{name: "mysql ca and client cert", driver: "mysql", certfile: "ca.pem", cert: "cert.pem", key: "key.pem"},
		{name: "client cert without ca", driver: "mysql", cert: "cert.pem", key: "key.pem", wantErr: "require -certfile"},
		{name: "cert without key", driver: "mysql", certfile: "ca.pem", cert: "cert.pem", wantErr: "must be used together"},
		{name: "key without cert", driver: "mysql", certfile: "ca.pem", key: "key.pem", wantErr: "must be used together"},
		{name: "tls flags with other driver", driver: "postgres", certfile: "ca.pem", wantErr: "only supported with the mysql driver"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateTLSOptions(tt.driver, tt.certfile, tt.cert, tt.key)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}
