package utils

import (
	"net"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo"
)

func IsManager(c echo.Context) bool {
	role, _ := c.Get(UserRoleKey).(string)
	return role == RoleManager
}

// For the sake of posterity... Because I'd probably be confused when next i come here.
// This function checks if the user is a manager and if they have access to the business they are trying to access.
// If they are not a manager, it returns true because owners and admins have access to all businesses.
// If they are a manager, it checks if the business ID is in the list of businesses they have access to.
func ManagerCanAccessBusiness(c echo.Context, businessID uuid.UUID) bool {
	if !IsManager(c) {
		return true
	}
	allowed, _ := c.Get(ManagerBusinessesKey).([]uuid.UUID)
	for _, id := range allowed {
		if id == businessID {
			return true
		}
	}
	return false
}

// AttemptLimiter is a tiny in-memory throttle for login-style endpoints.
// Fail() counts a bad attempt, Blocked() says if the key is locked, Reset() clears it after a success.
type AttemptLimiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	hits   map[string]*attempt
}

type attempt struct {
	count   int
	resetAt time.Time
}

func NewAttemptLimiter(max int, window time.Duration) *AttemptLimiter {
	return &AttemptLimiter{max: max, window: window, hits: make(map[string]*attempt)}
}

func (l *AttemptLimiter) Blocked(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	a, ok := l.hits[key]
	if !ok {
		return false
	}
	if time.Now().After(a.resetAt) {
		delete(l.hits, key)
		return false
	}
	return a.count >= l.max
}

func (l *AttemptLimiter) Fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()

	if len(l.hits) > 5000 {
		for k, v := range l.hits {
			if now.After(v.resetAt) {
				delete(l.hits, k)
			}
		}
	}

	a, ok := l.hits[key]
	if !ok || now.After(a.resetAt) {
		l.hits[key] = &attempt{count: 1, resetAt: now.Add(l.window)}
		return
	}
	a.count++
}

func (l *AttemptLimiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.hits, key)
}

// 5 wrong passwords per email+IP in 15 minutes, then 429 until the window ends.
var LoginLimiter = NewAttemptLimiter(5, 15*time.Minute)

// 3 verification-code emails per email+IP in 15 minutes to prevent mail spamming).
var CodeLimiter = NewAttemptLimiter(3, 15*time.Minute)

// Allow counts one request for key and says if it is still inside the limit.
// The second value is how long until the window resets (for the Retry-After header).
func (l *AttemptLimiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()

	if len(l.hits) > 20000 {
		for k, v := range l.hits {
			if now.After(v.resetAt) {
				delete(l.hits, k)
			}
		}
	}

	a, ok := l.hits[key]
	if !ok || now.After(a.resetAt) {
		l.hits[key] = &attempt{count: 1, resetAt: now.Add(l.window)}
		return true, 0
	}
	a.count++
	if a.count > l.max {
		return false, a.resetAt.Sub(now)
	}
	return true, 0
}

var (
	// 5 wrong codes per email in 15 minutes, from ANY ip so a bot network cannot spread guesses around
	VerifyLimiter = NewAttemptLimiter(5, 15*time.Minute)
	// 5 wrong passwords per email in 15 minutes, from ANY ip
	LoginEmailLimiter = NewAttemptLimiter(5, 15*time.Minute)
)

func ClientIP(c echo.Context) string {
	if name := os.Getenv("CLIENT_IP_HEADER"); name != "" {
		if v := strings.TrimSpace(strings.Split(c.Request().Header.Get(name), ",")[0]); net.ParseIP(v) != nil {
			return v
		}
	}
	host, _, err := net.SplitHostPort(c.Request().RemoteAddr)
	if err != nil {
		return c.Request().RemoteAddr
	}
	return host
}
