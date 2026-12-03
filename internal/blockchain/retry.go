package blockchain

import (
	"context"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"time"

	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"
)

const (
	retryBackoff     = 250 * time.Millisecond
	maxRetryAttempts = 5
)

func dialHTTP(url string) (*ethclient.Client, error) {
	client, err := rpc.DialOptions(context.Background(), url,
		rpc.WithHTTPClient(&http.Client{Transport: retryTransport{base: http.DefaultTransport}}))
	if err != nil {
		return nil, err
	}
	return ethclient.NewClient(client), nil
}

type retryTransport struct {
	base http.RoundTripper
}

func (t retryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	for attempt := 1; ; attempt++ {
		resp, err := t.base.RoundTrip(req)
		if err != nil || resp.StatusCode != http.StatusTooManyRequests ||
			attempt == maxRetryAttempts || req.GetBody == nil {
			return resp, err
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()

		wait := retryBackoff + rand.N(retryBackoff)
		slog.Warn("RPC rate limited the request, retrying", "attempt", attempt, "retryIn", wait)

		select {
		case <-req.Context().Done():
			return nil, req.Context().Err()
		case <-time.After(wait):
		}

		body, err := req.GetBody()
		if err != nil {
			return nil, err
		}
		req = req.Clone(req.Context())
		req.Body = body
	}
}
