package util_test

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/medama-io/medama/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetSet(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := t.Context()

		c := util.NewCache(ctx, time.Minute)
		defer c.Close()

		c.Set("sticky", "forever", 2*time.Minute)
		c.Set("hello", "Hello", 30*time.Second)
		hello, err := c.Get(ctx, "hello")
		require.NoError(t, err)
		require.Equal(t, "Hello", hello)

		synctest.Sleep(31 * time.Second)

		_, err = c.Get(ctx, "hello")
		require.ErrorIs(t, err, util.ErrCacheExpire)

		synctest.Sleep(time.Minute)

		_, err = c.Get(ctx, "hello")
		require.ErrorIs(t, err, util.ErrCacheMiss)

		_, err = c.Get(ctx, "sticky")
		require.NoError(t, err)
	})
}

func TestHas(t *testing.T) {
	ctx := t.Context()

	c := util.NewCache(ctx, time.Minute)
	defer c.Close()

	c.Set("hello", "Hello", time.Hour)
	ok, err := c.Has(ctx, "hello")
	assert.True(t, ok, "Cache miss")
	require.NoError(t, err, "Cache error")

	ok, err = c.Has(ctx, "404")
	assert.False(t, ok, "Cache hit")
	require.NoError(t, err, "Cache error")
}

func TestDelete(t *testing.T) {
	ctx := t.Context()

	c := util.NewCache(ctx, time.Minute)
	defer c.Close()

	c.Set("hello", "Hello", time.Hour)
	_, err := c.Get(ctx, "hello")
	require.NoError(t, err, "Cache miss")

	c.Delete("hello")

	_, err = c.Get(ctx, "hello")
	require.Error(t, err, "Cache value not deleted")
}

func TestRange(t *testing.T) {
	ctx := t.Context()

	c := util.NewCache(ctx, time.Minute)
	defer c.Close()

	c.Set("hello", "Hello", time.Hour)
	c.Set("world", "World", time.Hour)

	count := 0

	c.Range(ctx, func(_key, _value any) bool {
		count++
		return true
	})

	assert.Equal(t, 2, count, "Cache range mismatch")
}

func TestRangeTimer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := t.Context()

		c := util.NewCache(ctx, time.Minute)
		defer c.Close()

		c.Set("message", "Hello", time.Second)
		c.Set("world", "World", time.Second)
		synctest.Sleep(2 * time.Second)

		c.Range(ctx, func(key, _ any) bool {
			t.Errorf("unexpected expired key %v", key)

			return true
		})
	})
}
