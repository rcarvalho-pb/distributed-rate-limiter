package limiter

import (
	"fmt"
	"testing"
	"time"
)

func BenchmarkLocalLimiter_Allow(b *testing.B) {
	l := NewLocalLimiter(1000, 1000, 1*time.Minute, 1*time.Minute)

	scenarios := []int{1, 10, 100, 1000}

	for _, clients := range scenarios {
		b.Run(fmt.Sprintf("Clients-%d", clients), func(b *testing.B) {
			b.RunParallel(func(pb *testing.PB) {
				i := 0
				for pb.Next() {
					key := fmt.Sprintf("client-%d", i%clients)
					l.Allow(key)
					i++
				}
			})
		})
	}
}
