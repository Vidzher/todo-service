package cache

import (
	"context"
	"sync"
	"time"
)

type Clock interface {
	Now() time.Time
}

type SystemClock struct{}

func (SystemClock) Now() time.Time {
	return time.Now()
}

type item[V any] struct {
	value     V
	expiresAt time.Time
}

type Cache[K comparable, V any] struct {
	rwmu  sync.RWMutex
	ttl   time.Duration
	clock Clock
	items map[K]item[V]
}

func NewCache[K comparable, V any](ttl time.Duration, clock Clock) *Cache[K, V] {
	if clock == nil {
		clock = SystemClock{}
	}

	return &Cache[K, V]{
		rwmu:  sync.RWMutex{},
		ttl:   ttl,
		clock: clock,
		items: make(map[K]item[V]),
	}
}

func (c *Cache[K, V]) Get(k K) (V, bool) {
	c.rwmu.RLock()

	val, ok := c.items[k]
	if !ok {
		c.rwmu.RUnlock()

		var zero V
		return zero, false
	}

	c.rwmu.RUnlock()

	if c.clock.Now().After(val.expiresAt) {
		c.rwmu.Lock()
		delete(c.items, k)
		c.rwmu.Unlock()

		var zero V
		return zero, false
	}

	return val.value, true
}

func (c *Cache[K, V]) Set(k K, v V) {
	c.rwmu.Lock()
	defer c.rwmu.Unlock()

	val := item[V]{
		value:     v,
		expiresAt: c.clock.Now().Add(c.ttl),
	}

	c.items[k] = val
}

func (c *Cache[K, V]) Delete(k K) bool {
	c.rwmu.Lock()
	defer c.rwmu.Unlock()

	if _, ok := c.items[k]; !ok {
		return false
	}

	delete(c.items, k)
	return true
}

func (c *Cache[K, V]) GetOrLoad(
	ctx context.Context,
	k K,
	load func(ctx context.Context) (V, error),
) (V, error) {
	c.rwmu.RLock()

	val, ok := c.items[k]
	if ok && c.clock.Now().Before(val.expiresAt) {
		c.rwmu.RUnlock()
		return val.value, nil
	}

	c.rwmu.RUnlock()

	data, err := load(ctx)
	if err != nil {
		var zero V
		return zero, err
	}

	c.rwmu.Lock()
	c.items[k] = item[V]{
		value:     data,
		expiresAt: c.clock.Now().Add(c.ttl),
	}
	c.rwmu.Unlock()

	return data, nil
}
