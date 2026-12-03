package blockchain

import (
	"errors"
	"net/http"
	"testing"

	"github.com/ethereum/go-ethereum/rpc"
)

func TestIsRateLimited(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"http 429", rpc.HTTPError{StatusCode: http.StatusTooManyRequests, Status: "429 Too Many Requests"}, true},
		{"429 in the message", errors.New(`429 Too Many Requests: {"code":429}`), true},
		{"other http status", rpc.HTTPError{StatusCode: http.StatusBadGateway, Status: "502 Bad Gateway"}, false},
		{"nonce error", errors.New("nonce too low: next nonce 3, tx nonce 1"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isRateLimited(tt.err); got != tt.want {
				t.Errorf("isRateLimited(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}
