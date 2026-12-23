package retry

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

func TestIsRetryableUsesSharedHTTPStatusSet(t *testing.T) {
	for _, status := range []int{408, 429, 502, 503, 504} {
		if retryable, _ := IsRetryable(&HTTPStatusError{Status: status}); !retryable {
			t.Errorf("status %d was not retryable", status)
		}
	}
	for _, status := range []int{400, 403, 500, 501} {
		if retryable, _ := IsRetryable(&HTTPStatusError{Status: status}); retryable {
			t.Errorf("status %d was retryable", status)
		}
	}
}

func TestParseRetryAfterAcceptsSecondsAndHTTPDate(t *testing.T) {
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	if got := ParseRetryAfter("7", now); got != 7*time.Second {
		t.Fatalf("seconds Retry-After = %s", got)
	}
	if got := ParseRetryAfter(now.Add(90*time.Second).Format(http.TimeFormat), now); got != 90*time.Second {
		t.Fatalf("date Retry-After = %s", got)
	}
}

func TestDoDoesNotStartRetryPastContextDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	attempts := 0
	err := Do(ctx, 3, time.Second, func() error {
		attempts++
		return &HTTPStatusError{Status: http.StatusServiceUnavailable}
	})
	if err == nil || attempts != 1 {
		t.Fatalf("Do error=%v attempts=%d, want final first-attempt error", err, attempts)
	}
}

func TestDoStopsOnPermanentError(t *testing.T) {
	attempts := 0
	want := errors.New("permanent")
	err := Do(context.Background(), 3, time.Nanosecond, func() error {
		attempts++
		return &NonRetryableError{Err: want}
	})
	if !errors.Is(err, want) || attempts != 1 {
		t.Fatalf("Do error=%v attempts=%d", err, attempts)
	}
}
