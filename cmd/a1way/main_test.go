package main

import (
	"context"
	"io"
	"testing"
)

func TestRunErrors(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
	}{
		{"invalid config", map[string]string{"ADDR": "not-an-address"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := run(context.Background(), func(k string) string { return tt.env[k] }, io.Discard)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
		})
	}
}
