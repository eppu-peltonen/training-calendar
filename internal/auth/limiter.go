package auth

import (
	"sync"
	"time"
)

// Login attempts: a client that fails maxFailures times within LockoutWindow of its first
// failure is refused until that window has passed.
const (
	maxFailures   = 5
	LockoutWindow = 15 * time.Minute
)

// Limiter counts failed logins per client in memory. It is safe for concurrent use.
type Limiter struct {
	mu      sync.Mutex
	clients map[string]failures
}

type failures struct {
	count int
	since time.Time
}

// NewLimiter returns a limiter that has seen no failures.
func NewLimiter() *Limiter {
	return &Limiter{clients: map[string]failures{}}
}

// Allowed reports whether client may try to log in at now.
func (l *Limiter) Allowed(client string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	f, ok := l.clients[client]
	return !ok || f.expired(now) || f.count < maxFailures
}

// Failed counts a wrong password from client at now.
func (l *Limiter) Failed(client string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for c, f := range l.clients {
		if f.expired(now) {
			delete(l.clients, c)
		}
	}
	f := l.clients[client]
	if f.count == 0 {
		f.since = now
	}
	f.count++
	l.clients[client] = f
}

// Succeeded forgets client's failures.
func (l *Limiter) Succeeded(client string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.clients, client)
}

func (f failures) expired(now time.Time) bool {
	return !now.Before(f.since.Add(LockoutWindow))
}
