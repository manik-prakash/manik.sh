// Package github fetches and caches a GitHub user's contribution calendar
// for rendering as a terminal heatmap.
package github

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

const graphqlEndpoint = "https://api.github.com/graphql"

// Day is one day's contribution count.
type Day struct {
	Date  string
	Count int
}

// Calendar is a full contribution calendar, as weeks of days.
type Calendar struct {
	Weeks [][]Day
	Total int
}

// fetchFunc matches fetchCalendar's signature, overridable in tests so no
// real network call is needed to exercise the cache.
type fetchFunc func(ctx context.Context, token, username string) (*Calendar, error)

// Client fetches a single GitHub user's contribution calendar, caching the
// result in memory. One Client instance is shared across every SSH session,
// so a busy server makes at most one GitHub API call per TTL window,
// regardless of visitor traffic.
type Client struct {
	token string
	ttl   time.Duration
	fetch fetchFunc

	mu       sync.Mutex
	cached   *Calendar
	cachedAt time.Time
}

// NewClient builds a Client. token may be empty, in which case Calendar
// always returns an error (the Activity section shows a fallback message).
func NewClient(token string) *Client {
	return &Client{token: token, ttl: time.Hour, fetch: fetchCalendar}
}

// Calendar returns the cached contribution calendar, fetching fresh data if
// the cache is empty or older than the TTL. A failed refresh falls back to
// serving stale cached data if any exists, rather than erroring a visitor
// out of a section that was working a moment ago.
func (c *Client) Calendar(ctx context.Context, username string) (*Calendar, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.token == "" {
		return nil, fmt.Errorf("github: GITHUB_TOKEN not configured")
	}
	if c.cached != nil && time.Since(c.cachedAt) < c.ttl {
		return c.cached, nil
	}

	cal, err := c.fetch(ctx, c.token, username)
	if err != nil {
		if c.cached != nil {
			return c.cached, nil
		}
		return nil, err
	}
	c.cached = cal
	c.cachedAt = time.Now()
	return cal, nil
}

type graphqlRequest struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables"`
}

const contributionsQuery = `
query($login: String!) {
  user(login: $login) {
    contributionsCollection {
      contributionCalendar {
        totalContributions
        weeks {
          contributionDays {
            date
            contributionCount
          }
        }
      }
    }
  }
}`

func fetchCalendar(ctx context.Context, token, username string) (*Calendar, error) {
	body, err := json.Marshal(graphqlRequest{
		Query:     contributionsQuery,
		Variables: map[string]any{"login": username},
	})
	if err != nil {
		return nil, fmt.Errorf("github: encode request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, graphqlEndpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("github: build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("github: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github: unexpected status %d", resp.StatusCode)
	}

	var parsed struct {
		Data struct {
			User struct {
				ContributionsCollection struct {
					ContributionCalendar struct {
						TotalContributions int `json:"totalContributions"`
						Weeks              []struct {
							ContributionDays []struct {
								Date              string `json:"date"`
								ContributionCount int    `json:"contributionCount"`
							} `json:"contributionDays"`
						} `json:"weeks"`
					} `json:"contributionCalendar"`
				} `json:"contributionsCollection"`
			} `json:"user"`
		} `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("github: decode response: %w", err)
	}
	if len(parsed.Errors) > 0 {
		return nil, fmt.Errorf("github: %s", parsed.Errors[0].Message)
	}

	cal := &Calendar{Total: parsed.Data.User.ContributionsCollection.ContributionCalendar.TotalContributions}
	for _, w := range parsed.Data.User.ContributionsCollection.ContributionCalendar.Weeks {
		days := make([]Day, len(w.ContributionDays))
		for i, d := range w.ContributionDays {
			days[i] = Day{Date: d.Date, Count: d.ContributionCount}
		}
		cal.Weeks = append(cal.Weeks, days)
	}
	return cal, nil
}
