package services

import (
	"net/http"
	"sync"
	"time"
)

const defaultRateLimitWait = time.Minute

var rateLimitMutex sync.Mutex

var rateLimitBlockedUntil time.Time

func blockRateLimit(info RateLimitInfo) {
	now := time.Now()

	var blockedUntil time.Time

	if info.RetryAfter > 0 {
		blockedUntil = now.Add(info.RetryAfter)
	}

	if info.Remaining == 0 && info.ResetAt.After(blockedUntil) {
		blockedUntil = info.ResetAt
	}

	if !blockedUntil.After(now) {
		blockedUntil = now.Add(defaultRateLimitWait)
	}

	rateLimitMutex.Lock()
	defer rateLimitMutex.Unlock()

	if blockedUntil.After(rateLimitBlockedUntil) {
		rateLimitBlockedUntil = blockedUntil
	}
}

func checkRateLimit() error {
	rateLimitMutex.Lock()
	defer rateLimitMutex.Unlock()

	now := time.Now()

	if now.Before(rateLimitBlockedUntil) {
		info := parseRateLimit(nil)

		info.ResetAt = rateLimitBlockedUntil
		info.RetryAfter = rateLimitBlockedUntil.Sub(now)

		return &GitHubAPIError{
			StatusCode:        http.StatusTooManyRequests,
			Message:           "Limite de requêtes API atteinte",
			RateLimitExceeded: true,
			RateLimit:         info,
		}
	}

	rateLimitBlockedUntil = time.Time{}

	return nil
}
