package client

import (
	"fmt"
	"net/http"
	"time"
)

type RetryPolicy struct {
	MaxRetries      int
	BaseBackoff     time.Duration
	MaxBackoff      time.Duration
	RetryOnStatusFn func(int) bool
}

func DefaultRetryPolicy() *RetryPolicy {
	return &RetryPolicy{
		MaxRetries:  3,
		BaseBackoff: 200 * time.Millisecond,
		MaxBackoff:  10 * time.Second,
		RetryOnStatusFn: func(code int) bool {
			return code >= 500 || code == http.StatusTooManyRequests
		},
	}
}

func (c *ServiceClient) doWithRetry(req *http.Request) (*http.Response, error) {
	policy := c.retryPolicy
	if policy == nil {
		policy = DefaultRetryPolicy()
	}

	var lastErr error
	for attempt := 0; attempt <= policy.MaxRetries; attempt++ {
		resp, err := c.doRequest(req)

		if err != nil {
			lastErr = err
			if attempt < policy.MaxRetries {
				sleep := policy.backoff(attempt)
				select {
				case <-req.Context().Done():
					return nil, req.Context().Err()
				case <-time.After(sleep):
				}
				continue
			}
			break
		}

		if !policy.RetryOnStatusFn(resp.StatusCode) {
			if resp.StatusCode >= 400 {
				resp.Body.Close()
				lastErr = fmt.Errorf("request failed with status %d", resp.StatusCode)
				return nil, lastErr
			}
			return resp, nil
		}

		resp.Body.Close()

		if attempt < policy.MaxRetries {
			sleep := policy.backoff(attempt)
			select {
			case <-req.Context().Done():
				return nil, req.Context().Err()
			case <-time.After(sleep):
			}
			continue
		}

		lastErr = fmt.Errorf("request failed with status %d after %d retries", resp.StatusCode, policy.MaxRetries)
	}

	return nil, lastErr
}

func (p *RetryPolicy) backoff(attempt int) time.Duration {
	d := p.BaseBackoff * (1 << attempt)
	if d > p.MaxBackoff {
		d = p.MaxBackoff
	}
	jitter := time.Duration(float64(d) * 0.1 * (float64(attempt+1) - 0.5))
	return d + jitter
}
