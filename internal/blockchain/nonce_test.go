package blockchain

import (
	"errors"
	"sync"
	"testing"
)

func TestNoncesConcurrentSendsGetConsecutiveNonces(t *testing.T) {
	var n nonces
	var mu sync.Mutex
	seen := map[uint64]int{}
	reads := 0

	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := n.send(
				func() (uint64, error) { reads++; return 100, nil },
				func(nonce uint64) error {
					mu.Lock()
					seen[nonce]++
					mu.Unlock()
					return nil
				},
			)
			if err != nil {
				t.Errorf("send: %v", err)
			}
		}()
	}
	wg.Wait()

	if reads != 1 {
		t.Errorf("pending nonce read %d times, want 1", reads)
	}
	for nonce := uint64(100); nonce < 150; nonce++ {
		if seen[nonce] != 1 {
			t.Errorf("nonce %d used %d times, want 1", nonce, seen[nonce])
		}
	}
}

func TestNoncesRetryOnceAfterRejection(t *testing.T) {
	var n nonces
	pending := []uint64{5, 9}
	var used []uint64

	err := n.send(
		func() (uint64, error) { next := pending[0]; pending = pending[1:]; return next, nil },
		func(nonce uint64) error {
			used = append(used, nonce)
			if nonce == 5 {
				return errors.New("nonce too low: next nonce 9, tx nonce 5")
			}
			return nil
		},
	)
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if len(used) != 2 || used[0] != 5 || used[1] != 9 {
		t.Fatalf("nonces used = %v, want [5 9]", used)
	}
	if n.next != 10 {
		t.Errorf("next nonce = %d, want 10", n.next)
	}
}

func TestNoncesGiveUpAfterSecondRejection(t *testing.T) {
	var n nonces
	var used []uint64

	err := n.send(
		func() (uint64, error) { return 7, nil },
		func(nonce uint64) error {
			used = append(used, nonce)
			return errors.New("replacement transaction underpriced")
		},
	)
	if err == nil || len(used) != 2 {
		t.Fatalf("err = %v after %d attempts, want an error after 2", err, len(used))
	}
	if used[0] != 7 || used[1] != 8 {
		t.Errorf("nonces used = %v, want [7 8]", used)
	}
	if !n.known || n.next != 9 {
		t.Errorf("next = %d (known %v), want 9 past both taken nonces", n.next, n.known)
	}
}

func TestNoncesRereadAfterNonceTooHigh(t *testing.T) {
	var n nonces
	pending := []uint64{12, 10}
	var used []uint64

	err := n.send(
		func() (uint64, error) { next := pending[0]; pending = pending[1:]; return next, nil },
		func(nonce uint64) error {
			used = append(used, nonce)
			if nonce == 12 {
				return errors.New("nonce too high")
			}
			return nil
		},
	)
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if len(used) != 2 || used[1] != 10 || n.next != 11 {
		t.Errorf("nonces used = %v, next = %d, want [12 10] then 11", used, n.next)
	}
}

func TestNoncesRecoverNeverMovesBackwards(t *testing.T) {
	tests := []struct {
		name      string
		next      uint64
		err       string
		used      uint64
		wantNext  uint64
		wantKnown bool
		wantRetry bool
	}{
		{
			name: "too low jumps to the node's next nonce",
			next: 20, err: "nonce too low: next nonce 25, tx nonce 18", used: 18,
			wantNext: 25, wantKnown: true, wantRetry: true,
		},
		{
			name: "too low keeps a higher cached nonce",
			next: 30, err: "nonce too low: next nonce 25, tx nonce 18", used: 18,
			wantNext: 30, wantKnown: true, wantRetry: true,
		},
		{
			name: "underpriced skips the taken nonce only if the cache is behind",
			next: 40, err: "replacement transaction underpriced", used: 33,
			wantNext: 40, wantKnown: true, wantRetry: true,
		},
		{
			name: "already known moves past the taken nonce",
			next: 5, err: "already known", used: 5,
			wantNext: 6, wantKnown: true, wantRetry: true,
		},
		{
			name: "too high re-reads from the node",
			next: 50, err: "nonce too high", used: 49,
			wantKnown: false, wantRetry: true,
		},
		{
			name: "other errors re-read without retrying",
			next: 60, err: "insufficient funds for gas * price + value", used: 59,
			wantKnown: false, wantRetry: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n := nonces{next: tt.next, known: true}

			retry := n.recover(errors.New(tt.err), tt.used)

			if retry != tt.wantRetry {
				t.Errorf("retry = %v, want %v", retry, tt.wantRetry)
			}
			if n.known != tt.wantKnown {
				t.Errorf("known = %v, want %v", n.known, tt.wantKnown)
			}
			if tt.wantKnown && n.next != tt.wantNext {
				t.Errorf("next = %d, want %d", n.next, tt.wantNext)
			}
		})
	}
}

func TestNoncesKeepNonceAfterOtherErrors(t *testing.T) {
	var n nonces
	revert := errors.New("execution reverted")

	err := n.send(func() (uint64, error) { return 3, nil }, func(uint64) error { return revert })
	if !errors.Is(err, revert) {
		t.Fatalf("err = %v, want the revert", err)
	}
	if !n.known || n.next != 3 {
		t.Errorf("next = %d (known %v), want 3 kept for the next send", n.next, n.known)
	}
}

func TestNoncesWrapPendingReadError(t *testing.T) {
	var n nonces
	err := n.send(
		func() (uint64, error) { return 0, errors.New("429 Too Many Requests") },
		func(uint64) error { t.Fatal("transact called without a nonce"); return nil },
	)
	if !errors.Is(err, ErrPendingNonce) {
		t.Fatalf("err = %v, want ErrPendingNonce", err)
	}
}
