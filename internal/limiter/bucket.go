package limiter

import (
	"sync/atomic"
	"time"
)

type bucketState struct {
	tokens   float64
	lastNano int64
}

type Bucket struct {
	capacity float64
	rate     float64
	now      func() time.Time
	state    atomic.Pointer[bucketState]
}

func NewBucket(capacity, rate float64) *Bucket {
	b := &Bucket{
		capacity: capacity,
		rate:     rate,
		now:      time.Now,
	}

	bs := &bucketState{
		tokens:   capacity,
		lastNano: b.now().UnixNano(),
	}

	b.state.Store(bs)

	return b
}

func (b *Bucket) Allow() bool {
	for {
		now := b.now().UnixNano()
		bs := b.state.Load()

		delta := float64(now-bs.lastNano) / float64(time.Second)
		newTokens := bs.tokens + (delta * b.rate)

		if newTokens > b.capacity {
			newTokens = b.capacity
		}

		if newTokens >= 0.999 {
			nextTokens := newTokens - 1.0
			if nextTokens < 0 {
				nextTokens = 0
			}
			if b.state.CompareAndSwap(bs, &bucketState{tokens: nextTokens, lastNano: now}) {
				return true
			}
		}

		return false

	}
}
