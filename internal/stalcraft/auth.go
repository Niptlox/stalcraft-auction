package stalcraft

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type TokenManager struct {
	clientID     string
	clientSecret string
	endpoint     string
	httpClient   *http.Client

	mu        sync.Mutex
	token     string
	expiresAt time.Time
}

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int64  `json:"expires_in"`
}

func NewTokenManager(clientID, clientSecret, endpoint string, httpClient *http.Client) *TokenManager {
	return &TokenManager{
		clientID:     clientID,
		clientSecret: clientSecret,
		endpoint:     endpoint,
		httpClient:   httpClient,
	}
}

func (m *TokenManager) GetToken(ctx context.Context) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.token != "" && time.Now().Before(m.expiresAt) {
		return m.token, nil
	}

	form := url.Values{
		"grant_type":    {"client_credentials"},
		"client_id":     {m.clientID},
		"client_secret": {m.clientSecret},
		"scope":         {""},
	}
	req, err := http.NewRequestWithContext(
		ctx, http.MethodPost, m.endpoint, strings.NewReader(form.Encode()),
	)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("oauth request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("oauth: HTTP %d", resp.StatusCode)
	}
	var result tokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode oauth response: %w", err)
	}
	if result.AccessToken == "" {
		return "", fmt.Errorf("oauth returned empty access_token")
	}

	m.token = result.AccessToken
	m.expiresAt = time.Time{}
	ttl := time.Duration(result.ExpiresIn) * time.Second
	if ttl > 0 {
		margin := min(30*time.Second, ttl/10)
		m.expiresAt = time.Now().Add(ttl - margin)
	}
	return m.token, nil
}

func (m *TokenManager) Invalidate(oldToken string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.token == oldToken {
		m.token = ""
		m.expiresAt = time.Time{}
	}
}
