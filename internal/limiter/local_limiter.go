package limiter

import (
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	requestsCounter = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "rate_limiter_requests_total",
		Help: "Total de requisições processadas pelo rate limiter",
	}, []string{"result"})

	activeBucketsGauge = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "rate_limiter_active_buckets",
		Help: "Quantidade de buckets ativos em memória",
	})
)

type RateLimiter interface {
	Allow(key string) bool
}

type LocalLimiter struct {
	mu              sync.RWMutex
	buckets         map[string]*Bucket
	capacity        float64
	rate            float64
	maxIdleTime     time.Duration
	cleanupInterval time.Duration
}

func NewLocalLimiter(capacity, rate float64, maxIdleTime, cleanupInterval time.Duration) *LocalLimiter {
	l := &LocalLimiter{
		buckets:         make(map[string]*Bucket),
		capacity:        capacity,
		rate:            rate,
		maxIdleTime:     maxIdleTime,
		cleanupInterval: cleanupInterval,
	}

	go l.cleanupLoop()

	return l
}

func (l *LocalLimiter) cleanupLoop() {
	ticker := time.NewTicker(l.cleanupInterval)
	defer ticker.Stop()
	for range ticker.C {
		l.mu.Lock()
		for k := range l.buckets {
			elapsed := time.Since(time.Unix(0, l.buckets[k].state.Load().lastNano))
			if elapsed > l.maxIdleTime {
				delete(l.buckets, k)
			}
		}
		activeBucketsGauge.Set(float64(len(l.buckets)))
		l.mu.Unlock()
	}
}

func (l *LocalLimiter) Allow(key string) bool {
	l.mu.RLock()
	bucket, exists := l.buckets[key]
	l.mu.RUnlock()

	if exists {
		return bucket.Allow()
	}

	l.mu.Lock()
	b, exists := l.buckets[key]
	if !exists {
		b = NewBucket(l.capacity, l.rate)
		l.buckets[key] = b
	}
	l.mu.Unlock()

	allowed := b.Allow()
	if allowed {
		requestsCounter.WithLabelValues("allowed").Inc()
	} else {
		requestsCounter.WithLabelValues("blocked").Inc()
	}

	return allowed
}
