package middleware

import (
	"container/list"
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"toko-online/internal/adapter/delivery/http/httpx"
)

const maxKeysBawaan = 50000

type bucket struct {
	key      string
	tokens   float64
	lastSeen time.Time
}

type RateLimiter struct {
	mu       sync.Mutex
	buckets  map[string]*list.Element
	order    *list.List
	maxKeys  int
	evicted  int
	lastWarn time.Time
	rate     float64
	burst    float64
	now      func() time.Time
}

func NewRateLimiter(perMinute, burst int) *RateLimiter {
	return &RateLimiter{
		buckets: make(map[string]*list.Element),
		order:   list.New(),
		maxKeys: maxKeysBawaan,
		rate:    float64(perMinute) / 60.0,
		burst:   float64(burst),
		now:     time.Now,
	}
}

func (rl *RateLimiter) Allow(key string) (bool, time.Duration) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := rl.now()
	var b *bucket
	if e, ada := rl.buckets[key]; ada {
		b = e.Value.(*bucket)
		b.tokens += now.Sub(b.lastSeen).Seconds() * rl.rate
		if b.tokens > rl.burst {
			b.tokens = rl.burst
		}
		b.lastSeen = now
		rl.order.MoveToFront(e)
	} else {
		if rl.order.Len() >= rl.maxKeys {
			rl.evictOldest(now)
		}
		b = &bucket{key: key, tokens: rl.burst, lastSeen: now}
		rl.buckets[key] = rl.order.PushFront(b)
	}
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	wait := time.Duration((1 - b.tokens) / rl.rate * float64(time.Second))
	return false, wait
}

func (rl *RateLimiter) evictOldest(now time.Time) {
	e := rl.order.Back()
	if e == nil {
		return
	}
	rl.order.Remove(e)
	delete(rl.buckets, e.Value.(*bucket).key)
	rl.evicted++
	if now.Sub(rl.lastWarn) >= time.Minute {
		slog.Warn("rate limiter penuh, kunci terlama dibuang", "batas", rl.maxKeys, "dibuang", rl.evicted)
		rl.lastWarn = now
		rl.evicted = 0
	}
}

func (rl *RateLimiter) Cleanup(maxIdle time.Duration) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	batas := rl.now().Add(-maxIdle)
	for e := rl.order.Back(); e != nil; e = rl.order.Back() {
		b := e.Value.(*bucket)
		if !b.lastSeen.Before(batas) {
			break
		}
		rl.order.Remove(e)
		delete(rl.buckets, b.key)
	}
}

func (rl *RateLimiter) StartCleanup(ctx context.Context, setiap, maxIdle time.Duration) {
	go func() {
		ticker := time.NewTicker(setiap)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				rl.Cleanup(maxIdle)
			}
		}
	}()
}

func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ok, tunggu := rl.Allow(httpx.ClientIP(r))
		if !ok {
			slog.Warn("rate limit menolak permintaan", "ip", httpx.ClientIP(r), "path", r.URL.Path)
			httpx.WriteRateLimited(w, tunggu, "terlalu banyak percobaan, coba lagi nanti")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (rl *RateLimiter) MiddlewareByUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := UserIDFromContext(r.Context())
		if !ok {
			httpx.WriteError(w, http.StatusUnauthorized, "tidak terautentikasi")
			return
		}
		diizinkan, tunggu := rl.Allow(strconv.FormatInt(id, 10))
		if !diizinkan {
			slog.Warn("rate limit menolak permintaan pengguna", "user_id", id, "path", r.URL.Path)
			httpx.WriteRateLimited(w, tunggu, "terlalu banyak permintaan, coba lagi nanti")
			return
		}
		next.ServeHTTP(w, r)
	})
}
