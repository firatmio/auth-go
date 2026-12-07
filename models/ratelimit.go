package models

import (
	"context"
	"sync"
	"time"
)

type ClientInfo struct {
	Count       int
	WindowStart time.Time
}

type RateLimiter struct {
	Mu      sync.Mutex
	Clients map[string]*ClientInfo
	Limit   int
	Window  time.Duration
}

func (rl *RateLimiter) Allow(clientIP string) bool {
	rl.Mu.Lock()
	defer rl.Mu.Unlock()

	if rl.Limit <= 0 {
		return false
	}

	now := time.Now()
	client, exists := rl.Clients[clientIP]

	if !exists || time.Since(client.WindowStart) >= rl.Window {
		rl.Clients[clientIP] = &ClientInfo{
			Count:       1,
			WindowStart: now,
		}
		return true
	}

	client.Count++

	return client.Count <= rl.Limit
}

func (rl *RateLimiter) RetryAfter(clientIP string) time.Duration {
	rl.Mu.Lock()
	defer rl.Mu.Unlock()

	client, exists := rl.Clients[clientIP]
	if !exists {
		return 0
	}

	now := time.Now()
	remaining := rl.Window - now.Sub(client.WindowStart)

	if remaining < 0 {
		return 0
	}

	return remaining
}

func (rl *RateLimiter) StartCleanup(
	ctx context.Context,
	interval time.Duration,
) {
	if interval <= 0 {
		interval = time.Minute
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			rl.cleanup()
		}
	}
}

func (rl *RateLimiter) cleanup() {
	rl.Mu.Lock()
	defer rl.Mu.Unlock()

	now := time.Now()
	for ip, client := range rl.Clients {
		if now.Sub(client.WindowStart) >= rl.Window {
			delete(rl.Clients, ip)
		}
	}
}
