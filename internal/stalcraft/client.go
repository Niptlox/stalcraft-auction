package stalcraft

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/Niptlox/stalcraft-auction/internal/models"
)

const PageSize = 200

type RateLimiter interface {
	Wait(context.Context) error
	Block(context.Context, time.Duration) error
}

type Client struct {
	baseURL    string
	region     string
	httpClient *http.Client
	tokens     *TokenManager
	limiter    RateLimiter
}

func NewClient(baseURL, region string, httpClient *http.Client, tokens *TokenManager, limiter RateLimiter) *Client {
	return &Client{
		baseURL: baseURL, region: region, httpClient: httpClient,
		tokens: tokens, limiter: limiter,
	}
}

type pageResponse struct {
	Prices []models.HistoryRecord `json:"prices"`
}

func (c *Client) Page(ctx context.Context, seed string, offset int) ([]models.HistoryRecord, error) {
	endpoint := fmt.Sprintf("%s/%s/auction/%s/history",
		c.baseURL, url.PathEscape(c.region), url.PathEscape(seed))
	params := url.Values{
		"limit":      {strconv.Itoa(PageSize)},
		"offset":     {strconv.Itoa(offset)},
		"additional": {"false"},
	}

	invalidated := false
	for attempt := 0; attempt < 10; attempt++ {
		token, err := c.tokens.GetToken(ctx)
		if err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(
			ctx, http.MethodGet, endpoint+"?"+params.Encode(), nil,
		)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+token)
		if err := c.limiter.Wait(ctx); err != nil {
			return nil, fmt.Errorf("rate limiter: %w", err)
		}
		resp, err := c.httpClient.Do(req)
		if err != nil {
			if err := pause(ctx, time.Duration(min(attempt+1, 5))*time.Second); err != nil {
				return nil, err
			}
			continue
		}

		switch {
		case resp.StatusCode == http.StatusOK:
			var result pageResponse
			err := json.NewDecoder(resp.Body).Decode(&result)
			resp.Body.Close()
			if err != nil {
				return nil, fmt.Errorf("decode auction response: %w", err)
			}
			if result.Prices == nil {
				return nil, fmt.Errorf("auction response has no prices array")
			}
			for i := range result.Prices {
				if result.Prices[i].Amount == 0 {
					result.Prices[i].Amount = 1
				}
				if result.Prices[i].Time.IsZero() || result.Prices[i].Price < 0 ||
					result.Prices[i].Amount < 1 {
					return nil, fmt.Errorf("invalid history record")
				}
			}
			return result.Prices, nil
		case resp.StatusCode == http.StatusUnauthorized:
			resp.Body.Close()
			if invalidated {
				return nil, fmt.Errorf("auction unauthorized after token renewal")
			}
			c.tokens.Invalidate(token)
			invalidated = true
		case resp.StatusCode == http.StatusTooManyRequests:
			retryAfter := resp.Header.Get("Retry-After")
			resp.Body.Close()
			if err := c.limiter.Block(ctx, retryDelay(retryAfter)); err != nil {
				return nil, err
			}
		case resp.StatusCode >= 500:
			resp.Body.Close()
			if err := pause(ctx, time.Duration(min(attempt+1, 5))*time.Second); err != nil {
				return nil, err
			}
		default:
			code := resp.StatusCode
			resp.Body.Close()
			return nil, fmt.Errorf("auction API: HTTP %d", code)
		}
	}
	return nil, fmt.Errorf("download failed: seed=%s offset=%d", seed, offset)
}

func retryDelay(value string) time.Duration {
	if seconds, err := strconv.Atoi(value); err == nil && seconds >= 0 {
		return max(60*time.Second, time.Duration(seconds)*time.Second)
	}
	if date, err := http.ParseTime(value); err == nil {
		return max(60*time.Second, time.Until(date))
	}
	return 60 * time.Second
}

func pause(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
