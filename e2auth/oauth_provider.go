package e2auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// oauthHTTPClient is shared by all generic OAuth providers.
var oauthHTTPClient = &http.Client{Timeout: 15 * time.Second}

// OAuth2ProviderConfig describes a generic OAuth 2.0 authorization-code
// provider. It works with any standards-compliant server (Google, GitHub,
// GitLab, Keycloak, Auth0, ...).
type OAuth2ProviderConfig struct {
	// Name is the provider key used in /auth/oauth/:provider routes.
	Name string
	// AuthURL is the authorization endpoint.
	AuthURL string
	// TokenURL is the token endpoint.
	TokenURL string
	// UserInfoURL is the user-info endpoint returning JSON.
	UserInfoURL string
	// ClientID is the OAuth client identifier.
	ClientID string
	// ClientSecret is the OAuth client secret.
	ClientSecret string
	// RedirectURL is the absolute callback URL registered with the provider,
	// e.g. https://app.example.com/auth/oauth/google/callback. When empty,
	// the provider relies on the redirect_uri the callback passes in.
	RedirectURL string
	// Scopes are requested with space-joined semantics (OIDC: include "openid").
	Scopes []string
}

type genericOAuthProvider struct{ cfg OAuth2ProviderConfig }

var _ OAuthProvider = (*genericOAuthProvider)(nil)

// NewOAuth2Provider returns an OAuthProvider for a generic OAuth 2.0
// authorization-code server. Register it with WithOAuthProviders, keyed by
// cfg.Name.
func NewOAuth2Provider(cfg OAuth2ProviderConfig) OAuthProvider {
	return &genericOAuthProvider{cfg: cfg}
}

// NewGoogleOAuthProvider is a preset for Google sign-in.
func NewGoogleOAuthProvider(clientID, clientSecret, redirectURL string) OAuthProvider {
	return NewOAuth2Provider(OAuth2ProviderConfig{
		Name:         "google",
		AuthURL:      "https://accounts.google.com/o/oauth2/v2/auth",
		TokenURL:     "https://oauth2.googleapis.com/token",
		UserInfoURL:  "https://openidconnect.googleapis.com/v1/userinfo",
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes:       []string{"openid", "email", "profile"},
	})
}

// NewGitHubOAuthProvider is a preset for GitHub sign-in.
func NewGitHubOAuthProvider(clientID, clientSecret, redirectURL string) OAuthProvider {
	return NewOAuth2Provider(OAuth2ProviderConfig{
		Name:         "github",
		AuthURL:      "https://github.com/login/oauth/authorize",
		TokenURL:     "https://github.com/login/oauth/access_token",
		UserInfoURL:  "https://api.github.com/user",
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
	})
}

func (p *genericOAuthProvider) validate() error {
	if p.cfg.AuthURL == "" || p.cfg.TokenURL == "" || p.cfg.UserInfoURL == "" || p.cfg.ClientID == "" {
		return errors.New("e2auth: oauth provider requires AuthURL, TokenURL, UserInfoURL and ClientID")
	}
	return nil
}

// GetAuthURL builds the authorization endpoint URL with the given state.
func (p *genericOAuthProvider) GetAuthURL(state string) string {
	if p.validate() != nil {
		return ""
	}
	u, err := url.Parse(p.cfg.AuthURL)
	if err != nil {
		return ""
	}
	q := u.Query()
	q.Set("response_type", "code")
	q.Set("client_id", p.cfg.ClientID)
	if p.cfg.RedirectURL != "" {
		q.Set("redirect_uri", p.cfg.RedirectURL)
	}
	if state != "" {
		q.Set("state", state)
	}
	if len(p.cfg.Scopes) > 0 {
		q.Set("scope", strings.Join(p.cfg.Scopes, " "))
	}
	u.RawQuery = q.Encode()
	return u.String()
}

// ExchangeCode swaps the authorization code for tokens. redirectURI may be
// empty; the configured RedirectURL is then used.
func (p *genericOAuthProvider) ExchangeCode(code, redirectURI string) (string, string, error) {
	if err := p.validate(); err != nil {
		return "", "", err
	}
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"client_id":     {p.cfg.ClientID},
		"client_secret": {p.cfg.ClientSecret},
	}
	if redirectURI != "" {
		form.Set("redirect_uri", redirectURI)
	} else if p.cfg.RedirectURL != "" {
		form.Set("redirect_uri", p.cfg.RedirectURL)
	}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, p.cfg.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", "", fmt.Errorf("e2auth: oauth token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json") // GitHub defaults to form-encoded unless asked
	body, err := doOAuthRequest(req)
	if err != nil {
		return "", "", err
	}
	var tok struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		TokenType    string `json:"token_type"`
	}
	if err := json.Unmarshal(body, &tok); err != nil {
		return "", "", fmt.Errorf("e2auth: oauth token response: %w", err)
	}
	if tok.AccessToken == "" {
		return "", "", errors.New("e2auth: oauth token response missing access_token")
	}
	return tok.AccessToken, tok.RefreshToken, nil
}

// GetUserInfo fetches the user profile as a raw JSON map. e2auth probes the
// common key spellings (email/id/name/login/...) downstream.
func (p *genericOAuthProvider) GetUserInfo(accessToken string) (map[string]any, error) {
	if err := p.validate(); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, p.cfg.UserInfoURL, nil)
	if err != nil {
		return nil, fmt.Errorf("e2auth: oauth userinfo request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")
	body, err := doOAuthRequest(req)
	if err != nil {
		return nil, err
	}
	var info = map[string]any{}
	if err := json.Unmarshal(body, &info); err != nil {
		return nil, fmt.Errorf("e2auth: oauth userinfo response: %w", err)
	}
	return info, nil
}

func doOAuthRequest(req *http.Request) ([]byte, error) {
	resp, err := oauthHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("e2auth: oauth request: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("e2auth: oauth response body: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		msg := strings.TrimSpace(string(body))
		if len(msg) > 200 {
			msg = msg[:200]
		}
		return nil, fmt.Errorf("e2auth: oauth provider returned %s: %s", resp.Status, msg)
	}
	return body, nil
}
