package services

import (
	"net/http"
	"strconv"
	"time"
)

type RateLimitInfo struct {
	Limit      int
	Remaining  int
	Used       int
	ResetAt    time.Time
	RetryAfter time.Duration
}

func parseRateLimit(headers http.Header) RateLimitInfo {
	info := RateLimitInfo{
		Limit:     -1,
		Remaining: -1,
		Used:      -1,
	}

	if limit, err := strconv.Atoi(headers.Get("X-RateLimit-Limit")); err == nil && limit >= 0 {
		info.Limit = limit
	}

	if remaining, err := strconv.Atoi(headers.Get("X-RateLimit-Remaining")); err == nil && remaining >= 0 {
		info.Remaining = remaining
	}

	if used, err := strconv.Atoi(headers.Get("X-RateLimit-Used")); err == nil && used >= 0 {
		info.Used = used
	}

	if reset, err := strconv.ParseInt(headers.Get("X-RateLimit-Reset"), 10, 64); err == nil && reset > 0 {
		info.ResetAt = time.Unix(reset, 0).UTC()
	}

	if retryAfter, err := strconv.Atoi(headers.Get("Retry-After")); err == nil && retryAfter >= 0 {
		info.RetryAfter = time.Duration(retryAfter) * time.Second
	}

	return info
}

func isRateLimitExceeded(statusCode int, info RateLimitInfo) bool {
	if statusCode == http.StatusTooManyRequests {
		return true
	}

	if statusCode == http.StatusForbidden {
		return info.Remaining == 0 || info.RetryAfter > 0
	}

	return false
}
