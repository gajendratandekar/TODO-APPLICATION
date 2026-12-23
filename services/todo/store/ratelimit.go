package store

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/redis/go-redis/v9/maintnotifications"
)

// A Valkey that is down or stuck must not make requests wait.
const (
	valkeyStepTimeout = 200 * time.Millisecond // to connect, read or write
	valkeyCallTimeout = 500 * time.Millisecond // for one whole call
)

// window is how long the requests of a user are counted together.
const window = time.Minute

// Limiter counts the requests of each user in Valkey.
type Limiter struct {
	client *redis.Client
}

// NewLimiter returns a Limiter for the Valkey at addr. It does not connect yet,
// so it works when Valkey is off.
func NewLimiter(addr string) *Limiter {
	return &Limiter{client: redis.NewClient(&redis.Options{
		Addr:                  addr,
		DialTimeout:           valkeyStepTimeout,
		ReadTimeout:           valkeyStepTimeout,
		WriteTimeout:          valkeyStepTimeout,
		ContextTimeoutEnabled: true,
		// Try once: the next request tries again anyway.
		MaxRetries:    -1,
		DialerRetries: 1,
		// A feature of Redis cloud services that Valkey does not have.
		MaintNotificationsConfig: &maintnotifications.Config{Mode: maintnotifications.ModeDisabled},
	})}
}

// Close releases the connections.
func (l *Limiter) Close() error {
	return l.client.Close()
}

// Count adds one request of userID. It returns how many there are in the current
// window and how long the window still lasts. A window starts with the first
// request and lasts one minute.
func (l *Limiter) Count(ctx context.Context, userID string) (int64, time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, valkeyCallTimeout)
	defer cancel()

	key := "todo:ratelimit:" + userID
	var count *redis.IntCmd
	var left *redis.DurationCmd
	// One transaction, so that a counter can never be left without an expiry.
	_, err := l.client.TxPipelined(ctx, func(p redis.Pipeliner) error {
		count = p.Incr(ctx, key)
		p.ExpireNX(ctx, key, window) // only the first request starts the window
		left = p.PTTL(ctx, key)
		return nil
	})
	if err != nil {
		return 0, 0, fmt.Errorf("count request in Valkey: %w", err)
	}
	return count.Val(), left.Val(), nil
}

// Ping reports whether Valkey answers.
func (l *Limiter) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, valkeyCallTimeout)
	defer cancel()
	return l.client.Ping(ctx).Err()
}
