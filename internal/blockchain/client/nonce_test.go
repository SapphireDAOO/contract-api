package client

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

func TestNoncesReturnRejectionWithoutRetry(t *testing.T) {
	var n nonces
	pending := []uint64{5, 9}
	var used []uint64
	rejection := errors.New("nonce too low: next nonce 9, tx nonce 5")

	err := n.send(
		func() (uint64, error) { next := pending[0]; pending = pending[1:]; return next, nil },
		func(nonce uint64) error {
			used = append(used, nonce)
			return rejection
		},
	)
	if !errors.Is(err, rejection) {
		t.Fatalf("send error = %v, want nonce rejection", err)
	}
	if len(used) != 1 || used[0] != 5 {
		t.Fatalf("nonces used = %v, want [5]", used)
	}
	if n.known {
		t.Fatal("rejected nonce remained cached")
	}

	err = n.send(
		func() (uint64, error) { next := pending[0]; pending = pending[1:]; return next, nil },
		func(nonce uint64) error { used = append(used, nonce); return nil },
	)
	if err != nil || len(used) != 2 || used[1] != 9 || n.next != 10 {
		t.Fatalf("next request: error = %v, used = %v, next = %d; want nonce 9 then 10", err, used, n.next)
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
			return errors.New("nonce too high")
		},
	)
	if err == nil || len(used) != 1 || n.known {
		t.Fatalf("first request: error = %v, used = %v, known = %v", err, used, n.known)
	}

	err = n.send(
		func() (uint64, error) { next := pending[0]; pending = pending[1:]; return next, nil },
		func(nonce uint64) error { used = append(used, nonce); return nil },
	)
	if err != nil || len(used) != 2 || used[1] != 10 || n.next != 11 {
		t.Errorf("next request: error = %v, used = %v, next = %d; want nonce 10 then 11", err, used, n.next)
	}
}

func TestNoncesInvalidateAfterBroadcastFailure(t *testing.T) {
	n := nonces{next: 20, known: true}
	n.invalidate()
	if n.known {
		t.Fatal("failed broadcast left nonce cached")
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
