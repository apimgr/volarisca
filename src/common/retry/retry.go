package retry

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net"
	"net/http"
	"strconv"
	"syscall"
	"time"
)

const maxBackoff = 30 * time.Second

// HTTPStatusError carries the status and parsed Retry-After delay for retry decisions.
type HTTPStatusError struct {
	Status     int
	RetryAfter time.Duration
}

func (err *HTTPStatusError) Error() string {
	return fmt.Sprintf("http status %d", err.Status)
}

// NonRetryableError marks an error that must not be retried even if its cause is transient.
type NonRetryableError struct {
	Err error
}

func (err *NonRetryableError) Error() string { return err.Err.Error() }
func (err *NonRetryableError) Unwrap() error { return err.Err }

// IsRetryable reports whether an error is in the shared HTTP retry set.
func IsRetryable(err error) (bool, time.Duration) {
	var permanent *NonRetryableError
	if errors.As(err, &permanent) {
		return false, 0
	}
	var status *HTTPStatusError
	if errors.As(err, &status) {
		switch status.Status {
		case http.StatusRequestTimeout, http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
			return true, status.RetryAfter
		default:
			return false, 0
		}
	}
	var networkErr net.Error
	if errors.As(err, &networkErr) || errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, syscall.ECONNRESET) {
		return true, 0
	}
	return false, 0
}

// ParseRetryAfter parses the seconds or HTTP-date form of Retry-After.
func ParseRetryAfter(value string, now time.Time) time.Duration {
	if seconds, err := strconv.Atoi(value); err == nil && seconds > 0 {
		return time.Duration(seconds) * time.Second
	}
	if at, err := http.ParseTime(value); err == nil && at.After(now) {
		return at.Sub(now)
	}
	return 0
}

// Do retries only transient errors and stops when the context ends or the next wait exceeds its deadline.
func Do(ctx context.Context, retries int, delay time.Duration, operation func() error) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if retries < 0 {
		retries = 0
	}
	if delay <= 0 {
		delay = time.Second
	}
	var lastErr error
	for attempt := 0; attempt <= retries; attempt++ {
		if err := ctx.Err(); err != nil {
			if lastErr != nil {
				return lastErr
			}
			return err
		}
		lastErr = operation()
		if lastErr == nil {
			return nil
		}
		retryable, retryAfter := IsRetryable(lastErr)
		if !retryable || attempt == retries {
			return lastErr
		}
		wait := delay
		for shift := 0; shift < attempt && wait < maxBackoff; shift++ {
			wait *= 2
		}
		if wait > maxBackoff {
			wait = maxBackoff
		}
		wait = wait/2 + time.Duration(rand.N(int64(wait/2+1)))
		if retryAfter > 0 {
			wait = retryAfter
		}
		if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) < wait {
			return lastErr
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	return lastErr
}
