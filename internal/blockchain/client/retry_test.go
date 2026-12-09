package client

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestRetryTransportResendsAfterRateLimit(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if string(body) == "" {
			t.Error("retried request arrived without its body")
		}
		if calls.Add(1) < 3 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":"0x2a"}`))
	}))
	defer server.Close()

	client, err := dialHTTP(server.URL, "")
	if err != nil {
		t.Fatalf("dial: %v", err)
	}

	chainID, err := client.ChainID(context.Background())
	if err != nil {
		t.Fatalf("ChainID: %v", err)
	}
	if chainID.Int64() != 42 || calls.Load() != 3 {
		t.Errorf("chain id = %v after %d calls, want 42 after 3", chainID, calls.Load())
	}
}

func TestRetryTransportGivesUpAfterLimit(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()

	client, err := dialHTTP(server.URL, "")
	if err != nil {
		t.Fatalf("dial: %v", err)
	}

	_, err = client.ChainID(context.Background())
	if err == nil || !strings.Contains(err.Error(), "429") {
		t.Fatalf("err = %v, want a rate limit error", err)
	}
	if calls.Load() != maxRetryAttempts {
		t.Errorf("calls = %d, want %d", calls.Load(), maxRetryAttempts)
	}
}

func TestDialSendsOrigin(t *testing.T) {
	const origin = "https://sapphiredaotesting.com"
	tests := []struct {
		name   string
		origin string
		want   []string
	}{
		{name: "configured origin", origin: origin, want: []string{origin}},
		{name: "no origin", origin: "", want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got atomic.Value
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got.Store(r.Header.Values("Origin"))
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":"0x1"}`))
			}))
			defer server.Close()

			client, err := dialHTTP(server.URL, tt.origin)
			if err != nil {
				t.Fatalf("dial: %v", err)
			}
			if _, err := client.ChainID(context.Background()); err != nil {
				t.Fatalf("ChainID: %v", err)
			}

			values, _ := got.Load().([]string)
			if len(values) != len(tt.want) || (len(tt.want) == 1 && values[0] != tt.want[0]) {
				t.Errorf("Origin = %q, want %q", values, tt.want)
			}
		})
	}
}
