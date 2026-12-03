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
	attempts := 0

	err := n.send(
		func() (uint64, error) { return 7, nil },
		func(uint64) error { attempts++; return errors.New("replacement transaction underpriced") },
	)
	if err == nil || attempts != 2 {
		t.Fatalf("err = %v after %d attempts, want an error after 2", err, attempts)
	}
	if n.known {
		t.Error("nonce still cached after a rejection, want it re-read next time")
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
