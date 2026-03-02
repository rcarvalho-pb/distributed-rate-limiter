package limiter

import (
	"testing"
	"time"
)

func TestBucket_Refill(t *testing.T) {
	currTime := time.Now()
	mockNow := func() time.Time { return currTime }

	b := NewBucket(10, 10)
	b.now = mockNow

	for i := range 10 {
		if !b.Allow() {
			t.Fatalf("Deveria permitir a requisição %d", i)
		}
	}

	if b.Allow() {
		t.Error("Não deveria permitir requisição com balde vazio")
	}

	currTime = currTime.Add(500 * time.Millisecond)

	for i := range 5 {
		if !b.Allow() {
			t.Errorf("Deveria ter recarregado e permitido a requisição %d", i)
		}
	}

	if b.Allow() {
		t.Error("Deveria estar vazio novamente")
	}
}

func TestLocalLimiter_Cleanup(t *testing.T) {
	key := "user-to-expire"
	idle := 10 * time.Millisecond
	cleanup := 10 * time.Millisecond
	l := NewLocalLimiter(10, 10, idle, cleanup)

	l.Allow(key)
	l.mu.RLock()
	if _, exists := l.buckets[key]; !exists {
		t.Fatal("Bucket deveria existir")
	}
	l.mu.RUnlock()

	time.Sleep(50 * time.Millisecond)
	l.mu.RLock()
	defer l.mu.RUnlock()

	if _, exists := l.buckets[key]; exists {
		t.Error("Bucket ainda existe, cleanup falhou ou não rodou")
	}
}
