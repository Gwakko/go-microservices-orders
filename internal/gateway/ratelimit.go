package gateway

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// luaTokenBucket atomically checks and decrements a token bucket in Redis.
// Keys[1] = bucket key, ARGV[1] = maxTokens, ARGV[2] = refillRate, ARGV[3] = now (unix seconds as float).
const luaTokenBucket = `
local key = KEYS[1]
local max_tokens = tonumber(ARGV[1])
local refill_rate = tonumber(ARGV[2])
local now = tonumber(ARGV[3])

local data = redis.call("HMGET", key, "tokens", "last")
local tokens = tonumber(data[1])
local last = tonumber(data[2])

if tokens == nil then
    tokens = max_tokens
    last = now
end

local elapsed = math.max(0, now - last)
tokens = math.min(max_tokens, tokens + elapsed * refill_rate)

if tokens < 1 then
    local wait = (1 - tokens) / refill_rate
    return tostring(-wait)
end

tokens = tokens - 1
redis.call("HMSET", key, "tokens", tostring(tokens), "last", tostring(now))
redis.call("EXPIRE", key, math.ceil(max_tokens / refill_rate) + 1)
return "1"
`

// RateLimiter implements a per-client token bucket rate limiter backed by Redis.
type RateLimiter struct {
	client     *redis.Client
	maxTokens  float64
	refillRate float64
	script     *redis.Script
}

// NewRateLimiter creates a RateLimiter with the given Redis client, maximum tokens, and refill rate.
func NewRateLimiter(client *redis.Client, maxTokens, refillRate float64) *RateLimiter {
	return &RateLimiter{
		client:     client,
		maxTokens:  maxTokens,
		refillRate: refillRate,
		script:     redis.NewScript(luaTokenBucket),
	}
}

// Allow checks whether the given client IP is allowed to proceed under the rate limit.
// It returns true if allowed, false otherwise.
func (rl *RateLimiter) Allow(ctx context.Context, clientIP string) (bool, time.Duration, error) {
	key := fmt.Sprintf("ratelimit:%s", clientIP)
	now := float64(time.Now().UnixMilli()) / 1000.0

	result, err := rl.script.Run(ctx, rl.client, []string{key},
		rl.maxTokens, rl.refillRate, now,
	).Text()
	if err != nil {
		return false, 0, fmt.Errorf("rate limit script: %w", err)
	}

	if result == "1" {
		return true, 0, nil
	}

	// result is negative wait time in seconds.
	wait, err := strconv.ParseFloat(result, 64)
	if err != nil {
		return false, 0, fmt.Errorf("parse rate limit result: %w", err)
	}

	retryAfter := time.Duration(-wait * float64(time.Second))
	return false, retryAfter, nil
}

// RateLimitMiddleware applies per-client rate limiting to HTTP requests.
func (g *Gateway) RateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clientIP := extractClientIP(r)

		allowed, retryAfter, err := g.rateLimiter.Allow(r.Context(), clientIP)
		if err != nil {
			// On Redis failure, allow the request through (fail-open).
			next.ServeHTTP(w, r)
			return
		}

		if !allowed {
			seconds := int(retryAfter.Seconds()) + 1
			w.Header().Set("Retry-After", strconv.Itoa(seconds))
			writeJSONError(w, http.StatusTooManyRequests, "rate limit exceeded")
			return
		}

		next.ServeHTTP(w, r)
	})
}

func extractClientIP(r *http.Request) string {
	// Check X-Forwarded-For first for proxied requests.
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// Take the first IP in the chain.
		if idx := len(xff); idx > 0 {
			parts := net.ParseIP(xff)
			if parts != nil {
				return parts.String()
			}
			// If comma-separated, take first.
			for i := 0; i < len(xff); i++ {
				if xff[i] == ',' {
					ip := net.ParseIP(xff[:i])
					if ip != nil {
						return ip.String()
					}
					break
				}
			}
		}
	}

	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		if ip := net.ParseIP(xri); ip != nil {
			return ip.String()
		}
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
