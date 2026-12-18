package redisstorage

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Limiter struct {
	client   *redis.Client
	keys     []string
	interval int64
}

func New(client *redis.Client, key string, rpm int) (*Limiter, error) {
	if rpm < 1 || rpm > 25 || key == "" {
		return nil, fmt.Errorf("requests_per_minute must be 1..25 and key nonempty")
	}
	return &Limiter{
		client:   client,
		keys:     []string{key + ":gate", key + ":blocked"},
		interval: (60000+int64(rpm)-1)/int64(rpm) + 1,
	}, nil
}

var waitScript = redis.NewScript(`
local blocked = redis.call('PTTL', KEYS[2])
if blocked > 0 then return blocked end
if redis.call('SET', KEYS[1], '1', 'PX', ARGV[1], 'NX') then
    return 0
end
local gate = redis.call('PTTL', KEYS[1])
if gate < 1 then return 1 end
return gate
`)

func (l *Limiter) Wait(ctx context.Context) error {
	for {
		ms, err := waitScript.Run(ctx, l.client, l.keys, l.interval).Int64()
		if err != nil {
			return err
		}
		if ms == 0 {
			return nil
		}
		timer := time.NewTimer(time.Duration(ms) * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

var blockScript = redis.NewScript(`
local current = redis.call('PTTL', KEYS[1])
local wanted = tonumber(ARGV[1])
if current < wanted then
    redis.call('SET', KEYS[1], '1', 'PX', wanted)
end
return 1
`)

func (l *Limiter) Block(ctx context.Context, delay time.Duration) error {
	_, err := blockScript.Run(ctx, l.client, l.keys[1:], delay.Milliseconds()).Result()
	return err
}
