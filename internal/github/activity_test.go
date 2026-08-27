package github

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCalendarMissingTokenReturnsError(t *testing.T) {
	c := NewClient("")
	_, err := c.Calendar(context.Background(), "manik-prakash")
	if err == nil {
		t.Fatalf("expected an error when GITHUB_TOKEN is unset")
	}
}

func TestCalendarCachesWithinTTL(t *testing.T) {
	calls := 0
	c := &Client{
		token: "fake-token",
		ttl:   time.Hour,
		fetch: func(ctx context.Context, token, username string) (*Calendar, error) {
			calls++
			return &Calendar{Total: 42}, nil
		},
	}

	for range 3 {
		cal, err := c.Calendar(context.Background(), "manik-prakash")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cal.Total != 42 {
			t.Fatalf("expected total 42, got %d", cal.Total)
		}
	}
	if calls != 1 {
		t.Fatalf("expected exactly 1 fetch within the TTL window, got %d", calls)
	}
}

func TestCalendarRefetchesAfterTTLExpires(t *testing.T) {
	calls := 0
	c := &Client{
		token: "fake-token",
		ttl:   time.Millisecond,
		fetch: func(ctx context.Context, token, username string) (*Calendar, error) {
			calls++
			return &Calendar{Total: calls}, nil
		},
	}

	if _, err := c.Calendar(context.Background(), "manik-prakash"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	time.Sleep(2 * time.Millisecond)
	if _, err := c.Calendar(context.Background(), "manik-prakash"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if calls != 2 {
		t.Fatalf("expected 2 fetches after TTL expiry, got %d", calls)
	}
}

func TestCalendarServesStaleDataOnFetchFailure(t *testing.T) {
	calls := 0
	c := &Client{
		token: "fake-token",
		ttl:   time.Millisecond,
		fetch: func(ctx context.Context, token, username string) (*Calendar, error) {
			calls++
			if calls == 1 {
				return &Calendar{Total: 7}, nil
			}
			return nil, errors.New("boom")
		},
	}

	if _, err := c.Calendar(context.Background(), "manik-prakash"); err != nil {
		t.Fatalf("unexpected error on first fetch: %v", err)
	}
	time.Sleep(2 * time.Millisecond)

	cal, err := c.Calendar(context.Background(), "manik-prakash")
	if err != nil {
		t.Fatalf("expected stale data to be served instead of an error, got: %v", err)
	}
	if cal.Total != 7 {
		t.Fatalf("expected stale cached total 7, got %d", cal.Total)
	}
}

func TestCalendarReturnsErrorWhenNoCacheAndFetchFails(t *testing.T) {
	c := &Client{
		token: "fake-token",
		ttl:   time.Hour,
		fetch: func(ctx context.Context, token, username string) (*Calendar, error) {
			return nil, errors.New("malformed response")
		},
	}

	_, err := c.Calendar(context.Background(), "manik-prakash")
	if err == nil {
		t.Fatalf("expected an error when there's no cache and the fetch fails")
	}
}
