package oauth

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Config struct {
	GoogleClientID     string
	GoogleClientSecret string
	GitHubClientID     string
	GitHubClientSecret string
	RedirectURL        string
}

type Provider string

const (
	Google Provider = "google"
	GitHub Provider = "github"
)

type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

type UserInfo struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

type StateStore struct {
	states map[string]time.Time
}

func NewStateStore() *StateStore {
	return &StateStore{states: make(map[string]time.Time)}
}

func (s *StateStore) Generate() string {
	b := make([]byte, 32)
	rand.Read(b)
	state := base64.URLEncoding.EncodeToString(b)
	s.states[state] = time.Now().Add(10 * time.Minute)
	return state
}

func (s *StateStore) Validate(state string) bool {
	if exp, ok := s.states[state]; ok {
		if time.Now().Before(exp) {
			delete(s.states, state)
			return true
		}
		delete(s.states, state)
	}
	return false
}

type Client struct {
	cfg        Config
	httpClient *http.Client
	stateStore *StateStore
}

func NewClient(cfg Config) *Client {
	return &Client{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		stateStore: NewStateStore(),
	}
}

func (c *Client) AuthURL(provider Provider) (string, string) {
	state := c.stateStore.Generate()

	switch provider {
	case Google:
		scope := "https://www.googleapis.com/auth/userinfo.email https://www.googleapis.com/auth/userinfo.profile"
		url := fmt.Sprintf(
			"https://accounts.google.com/o/oauth2/v2/auth?client_id=%s&redirect_uri=%s&response_type=code&scope=%s&state=%s",
			c.cfg.GoogleClientID, c.cfg.RedirectURL, scope, state,
		)
		return url, state
	case GitHub:
		scope := "user:email"
		url := fmt.Sprintf(
			"https://github.com/login/oauth/authorize?client_id=%s&redirect_uri=%s&scope=%s&state=%s",
			c.cfg.GitHubClientID, c.cfg.RedirectURL, scope, state,
		)
		return url, state
	}
	return "", state
}

func (c *Client) ExchangeCode(provider Provider, code string) (*TokenResponse, error) {
	switch provider {
	case Google:
		data := url.Values{}
		data.Set("client_id", c.cfg.GoogleClientID)
		data.Set("client_secret", c.cfg.GoogleClientSecret)
		data.Set("code", code)
		data.Set("grant_type", "authorization_code")
		data.Set("redirect_uri", c.cfg.RedirectURL)
		resp, err := c.httpClient.PostForm("https://oauth2.googleapis.com/token", data)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != 200 {
			return nil, fmt.Errorf("google token exchange failed: %s", string(body))
		}
		var token TokenResponse
		json.Unmarshal(body, &token)
		return &token, nil

	case GitHub:
		resp, err := c.httpClient.Post("https://github.com/login/oauth/access_token", "application/json", strings.NewReader(fmt.Sprintf(
			`{"client_id":"%s","client_secret":"%s","code":"%s","redirect_uri":"%s"}`,
			c.cfg.GitHubClientID, c.cfg.GitHubClientSecret, code, c.cfg.RedirectURL,
		)))
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != 200 {
			return nil, fmt.Errorf("github token exchange failed: %s", string(body))
		}
		var token TokenResponse
		parts := strings.Split(string(body), "&")
		for _, part := range parts {
			kv := strings.Split(part, "=")
			if len(kv) == 2 {
				switch kv[0] {
				case "access_token":
					token.AccessToken = kv[1]
				case "token_type":
					token.TokenType = kv[1]
				case "expires_in":
					fmt.Sscanf(kv[1], "%d", &token.ExpiresIn)
				}
			}
		}
		if token.AccessToken == "" {
			return nil, fmt.Errorf("github token exchange: no access token received")
		}
		return &token, nil
	}
	return nil, fmt.Errorf("unknown provider")
}

func (c *Client) GetUserInfo(provider Provider, accessToken string) (*UserInfo, error) {
	switch provider {
	case Google:
		req, _ := http.NewRequest("GET", "https://www.googleapis.com/oauth2/v2/userinfo", nil)
		req.Header.Set("Authorization", "Bearer "+accessToken)
		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != 200 {
			return nil, fmt.Errorf("google user info failed: %s", string(body))
		}
		var user UserInfo
		json.Unmarshal(body, &user)
		return &user, nil

	case GitHub:
		req, _ := http.NewRequest("GET", "https://api.github.com/user", nil)
		req.Header.Set("Authorization", "Bearer "+accessToken)
		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != 200 {
			return nil, fmt.Errorf("github user info failed: %s", string(body))
		}
		var user struct {
			ID    string `json:"id"`
			Email string `json:"email"`
			Name  string `json:"name"`
		}
		json.Unmarshal(body, &user)

		if user.Email == "" {
			emailResp, _ := c.httpClient.Get("https://api.github.com/user/emails")
			if emailResp != nil && emailResp.StatusCode == 200 {
				defer emailResp.Body.Close()
				emailsBody, _ := io.ReadAll(emailResp.Body)
				var emails []struct {
					Email    string `json:"email"`
					Primary  bool   `json:"primary"`
					Verified bool   `json:"verified"`
				}
				json.Unmarshal(emailsBody, &emails)
				for _, e := range emails {
					if e.Primary && e.Verified {
						user.Email = e.Email
						break
					}
				}
			}
		}

		return &UserInfo{
			ID:    fmt.Sprintf("gh_%s", user.ID),
			Email: user.Email,
			Name:  user.Name,
		}, nil
	}
	return nil, fmt.Errorf("unknown provider")
}

func (c *Client) ValidateState(state string) bool {
	return c.stateStore.Validate(state)
}

func GenerateOAuthUserID(provider Provider, externalID string) string {
	switch provider {
	case Google:
		return fmt.Sprintf("g_%s", externalID)
	case GitHub:
		return fmt.Sprintf("gh_%s", externalID)
	}
	return uuid.New().String()
}
