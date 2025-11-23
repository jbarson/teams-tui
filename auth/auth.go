package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"teams-tui/config"
)

const (
	deviceCodeEndpoint = "https://login.microsoftonline.com/%s/oauth2/v2.0/devicecode"
	tokenEndpoint      = "https://login.microsoftonline.com/%s/oauth2/v2.0/token"
	scope              = "https://graph.microsoft.com/.default offline_access"
)

// DeviceCodeResponse represents the response from device code endpoint
type DeviceCodeResponse struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURI string `json:"verification_uri"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
	Message         string `json:"message"`
}

// TokenResponse represents the OAuth token response
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	TokenType    string `json:"token_type"`
	ExpiresAt    time.Time
}

// TokenStorage handles token persistence
type TokenStorage struct {
	path string
}

// NewTokenStorage creates a new token storage instance
func NewTokenStorage(path string) *TokenStorage {
	return &TokenStorage{path: path}
}

// LoadToken loads a token from disk
func (ts *TokenStorage) LoadToken() (*TokenResponse, error) {
	data, err := os.ReadFile(ts.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read token file: %w", err)
	}

	var token TokenResponse
	if err := json.Unmarshal(data, &token); err != nil {
		return nil, fmt.Errorf("failed to parse token file: %w", err)
	}

	return &token, nil
}

// SaveToken saves a token to disk
func (ts *TokenStorage) SaveToken(token *TokenResponse) error {
	// Create directory if it doesn't exist
	dir := filepath.Dir(ts.path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create token directory: %w", err)
	}

	data, err := json.MarshalIndent(token, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal token: %w", err)
	}

	if err := os.WriteFile(ts.path, data, 0600); err != nil {
		return fmt.Errorf("failed to write token file: %w", err)
	}

	return nil
}

// Authenticator handles OAuth authentication
type Authenticator struct {
	clientID   string
	tenantID   string
	storage    *TokenStorage
	httpClient *http.Client
}

// NewAuthenticator creates a new authenticator
func NewAuthenticator(cfg *config.Config) *Authenticator {
	return &Authenticator{
		clientID:   cfg.ClientID,
		tenantID:   cfg.TenantID,
		storage:    NewTokenStorage(cfg.TokenPath),
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// GetToken retrieves a valid access token, refreshing if necessary
func (a *Authenticator) GetToken(ctx context.Context) (string, error) {
	// Try to load existing token
	token, err := a.storage.LoadToken()
	if err != nil {
		return "", fmt.Errorf("failed to load token: %w", err)
	}

	// If no token or expired, authenticate
	if token == nil || time.Now().After(token.ExpiresAt.Add(-5*time.Minute)) {
		if token != nil && token.RefreshToken != "" {
			// Try to refresh
			newToken, err := a.refreshToken(ctx, token.RefreshToken)
			if err == nil {
				token = newToken
				if err := a.storage.SaveToken(token); err != nil {
					return "", fmt.Errorf("failed to save refreshed token: %w", err)
				}
			} else {
				// Refresh failed, need new authentication
				token, err = a.authenticate(ctx)
				if err != nil {
					return "", err
				}
			}
		} else {
			// No token or no refresh token, authenticate
			token, err = a.authenticate(ctx)
			if err != nil {
				return "", err
			}
		}
	}

	return token.AccessToken, nil
}

// authenticate performs device code flow authentication
func (a *Authenticator) authenticate(ctx context.Context) (*TokenResponse, error) {
	// Step 1: Get device code
	deviceCode, err := a.getDeviceCode(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get device code: %w", err)
	}

	// Step 2: Display user code and verification URL
	fmt.Printf("\n%s\n\n", deviceCode.Message)
	fmt.Printf("Visit: %s\n", deviceCode.VerificationURI)
	fmt.Printf("Enter code: %s\n\n", deviceCode.UserCode)
	fmt.Println("Waiting for authentication...")

	// Step 3: Poll for token
	token, err := a.pollForToken(ctx, deviceCode)
	if err != nil {
		return nil, fmt.Errorf("authentication failed: %w", err)
	}

	// Save token
	if err := a.storage.SaveToken(token); err != nil {
		return nil, fmt.Errorf("failed to save token: %w", err)
	}

	fmt.Println("Authentication successful!")
	return token, nil
}

// getDeviceCode requests a device code from Azure AD
func (a *Authenticator) getDeviceCode(ctx context.Context) (*DeviceCodeResponse, error) {
	endpoint := fmt.Sprintf(deviceCodeEndpoint, a.tenantID)

	data := url.Values{}
	data.Set("client_id", a.clientID)
	data.Set("scope", scope)

	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("device code request failed: %s - %s", resp.Status, string(body))
	}

	var deviceCode DeviceCodeResponse
	if err := json.NewDecoder(resp.Body).Decode(&deviceCode); err != nil {
		return nil, err
	}

	return &deviceCode, nil
}

// pollForToken polls for the access token
func (a *Authenticator) pollForToken(ctx context.Context, deviceCode *DeviceCodeResponse) (*TokenResponse, error) {
	endpoint := fmt.Sprintf(tokenEndpoint, a.tenantID)
	interval := time.Duration(deviceCode.Interval) * time.Second
	if interval == 0 {
		interval = 5 * time.Second
	}
	expiresAt := time.Now().Add(time.Duration(deviceCode.ExpiresIn) * time.Second)

	for time.Now().Before(expiresAt) {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		data := url.Values{}
		data.Set("grant_type", "urn:ietf:params:oauth:grant-type:device_code")
		data.Set("client_id", a.clientID)
		data.Set("device_code", deviceCode.DeviceCode)

		req, err := http.NewRequestWithContext(ctx, "POST", endpoint, strings.NewReader(data.Encode()))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		resp, err := a.httpClient.Do(req)
		if err != nil {
			return nil, err
		}

		if resp.StatusCode == http.StatusOK {
			var token TokenResponse
			if err := json.NewDecoder(resp.Body).Decode(&token); err != nil {
				resp.Body.Close()
				return nil, err
			}
			resp.Body.Close()
			token.ExpiresAt = time.Now().Add(time.Duration(token.ExpiresIn) * time.Second)
			return &token, nil
		}

		// Check for pending authorization
		if resp.StatusCode == http.StatusBadRequest {
			var errorResp struct {
				Error string `json:"error"`
			}
			json.NewDecoder(resp.Body).Decode(&errorResp)
			resp.Body.Close()

			if errorResp.Error == "authorization_pending" {
				time.Sleep(interval)
				continue
			}
			if errorResp.Error == "slow_down" {
				interval += 5 * time.Second
				time.Sleep(interval)
				continue
			}
			// If it's a bad request but not one of the expected errors, continue polling
			time.Sleep(interval)
			continue
		}

		// For any other status code, close the body and continue
		resp.Body.Close()
		time.Sleep(interval)
	}

	return nil, fmt.Errorf("authentication timed out")
}

// refreshToken refreshes an access token using a refresh token
func (a *Authenticator) refreshToken(ctx context.Context, refreshToken string) (*TokenResponse, error) {
	endpoint := fmt.Sprintf(tokenEndpoint, a.tenantID)

	data := url.Values{}
	data.Set("grant_type", "refresh_token")
	data.Set("client_id", a.clientID)
	data.Set("refresh_token", refreshToken)
	data.Set("scope", scope)

	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("token refresh failed: %s - %s", resp.Status, string(body))
	}

	var token TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&token); err != nil {
		return nil, err
	}

	token.ExpiresAt = time.Now().Add(time.Duration(token.ExpiresIn) * time.Second)
	return &token, nil
}
