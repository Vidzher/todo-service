package cache

import (
	"sync"
	"testing"
	"time"

	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	"github.com/stretchr/testify/require"
)

type fakeClock struct {
	now time.Time
}

func (c *fakeClock) Now() time.Time {
	return c.now
}

func (c *fakeClock) Advance(delta time.Duration) {
	c.now = c.now.Add(delta)
}

func TestCacheTTLExpiration(t *testing.T) {
	ttl := time.Duration(5 * time.Minute)
	user := domain_user.NewUser(1, "test", "test@mail.com")

	cases := []struct {
		name        string
		timeD1      time.Duration
		timeD2      time.Duration
		firstCheck  bool
		secondCheck bool
		result      bool
	}{
		{
			name:        "Expired cache",
			timeD1:      time.Duration(2 * time.Minute),
			timeD2:      time.Duration(5 * time.Minute),
			firstCheck:  true,
			secondCheck: true,
			result:      false,
		},
		{
			name:        "Live cache",
			timeD1:      time.Duration(2 * time.Minute),
			timeD2:      time.Duration(1 * time.Minute),
			firstCheck:  true,
			secondCheck: true,
			result:      true,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			clock := &fakeClock{
				now: time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC),
			}
			cache := NewCache[int, domain_user.User](ttl, clock)

			cache.Set(user.ID, user)

			_, ok := cache.Get(user.ID)
			require.Equal(t, c.firstCheck, ok)

			clock.Advance(c.timeD1)

			_, ok = cache.Get(user.ID)
			require.Equal(t, c.secondCheck, ok)

			clock.Advance(c.timeD2)

			_, ok = cache.Get(user.ID)
			require.Equal(t, c.result, ok)
		})
	}
}

func TestCacheRace(t *testing.T) {
	ttl := time.Duration(5 * time.Minute)
	goroutines := 100

	cache := NewCache[int, int](ttl, nil)
	cache.Set(1, 0)

	var wg sync.WaitGroup

	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()

			cache.Set(1, goroutines+i)
			_, _ = cache.Get(1)
		}()
	}

	wg.Wait()
}

func BenchmarkCacheGet(b *testing.B) {
	ttl := time.Duration(5 * time.Minute)
	cache := NewCache[int, int](ttl, nil)

	cache.Set(1, 2)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, _ = cache.Get(1)
	}
}
