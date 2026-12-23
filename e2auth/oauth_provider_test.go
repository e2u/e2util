package e2auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestGenericOAuthGetAuthURL(t *testing.T) {
	p := NewOAuth2Provider(OAuth2ProviderConfig{
		Name:        "test",
		AuthURL:     "https://idp.example.com/authorize",
		TokenURL:    "https://idp.example.com/token",
		UserInfoURL: "https://idp.example.com/userinfo",
		ClientID:    "client-123",
		RedirectURL: "https://app.example.com/auth/oauth/test/callback",
		Scopes:      []string{"openid", "email"},
	})
	raw := p.GetAuthURL("state-xyz")
	if raw == "" {
		t.Fatal("empty auth url")
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("response_type") != "code" || q.Get("client_id") != "client-123" ||
		q.Get("state") != "state-xyz" || q.Get("scope") != "openid email" ||
		q.Get("redirect_uri") != "https://app.example.com/auth/oauth/test/callback" {
		t.Fatalf("unexpected auth url: %s", raw)
	}
}

func TestGenericOAuthGetAuthURLInvalidConfig(t *testing.T) {
	p := NewOAuth2Provider(OAuth2ProviderConfig{Name: "broken"})
	if got := p.GetAuthURL("s"); got != "" {
		t.Fatalf("expected empty url for invalid config, got %q", got)
	}
}

func TestGenericOAuthExchangeCode(t *testing.T) {
	var gotForm url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		gotForm = r.PostForm
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "access-1",
			"refresh_token": "refresh-1",
			"token_type":    "bearer",
		})
	}))
	defer srv.Close()

	p := NewOAuth2Provider(OAuth2ProviderConfig{
		Name:         "test",
		AuthURL:      "https://idp.example.com/authorize",
		TokenURL:     srv.URL,
		UserInfoURL:  "https://idp.example.com/userinfo",
		ClientID:     "client-123",
		ClientSecret: "sec",
		RedirectURL:  "https://app.example.com/cb",
	})
	acc, refresh, err := p.ExchangeCode("code-1", "")
	if err != nil {
		t.Fatal(err)
	}
	if acc != "access-1" || refresh != "refresh-1" {
		t.Fatalf("tokens = %q/%q", acc, refresh)
	}
	if gotForm.Get("grant_type") != "authorization_code" || gotForm.Get("code") != "code-1" ||
		gotForm.Get("client_id") != "client-123" || gotForm.Get("redirect_uri") != "https://app.example.com/cb" {
		t.Fatalf("unexpected token request form: %v", gotForm)
	}
}

func TestGenericOAuthExchangeCodePrefersPassedRedirect(t *testing.T) {
	var gotRedirect string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		gotRedirect = r.PostForm.Get("redirect_uri")
		_, _ = w.Write([]byte(`{"access_token":"a"}`))
	}))
	defer srv.Close()

	p := NewOAuth2Provider(OAuth2ProviderConfig{
		Name:        "test",
		AuthURL:     "https://idp.example.com/authorize",
		TokenURL:    srv.URL,
		UserInfoURL: "https://idp.example.com/userinfo",
		ClientID:    "c",
		RedirectURL: "https://configured.example.com/cb",
	})
	if _, _, err := p.ExchangeCode("code", "https://caller.example.com/cb"); err != nil {
		t.Fatal(err)
	}
	if gotRedirect != "https://caller.example.com/cb" {
		t.Fatalf("redirect_uri = %q, want caller-provided value", gotRedirect)
	}
}

func TestGenericOAuthExchangeCodeErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)
	}))
	defer srv.Close()

	p := NewOAuth2Provider(OAuth2ProviderConfig{
		Name:        "test",
		AuthURL:     "https://idp.example.com/authorize",
		TokenURL:    srv.URL,
		UserInfoURL: "https://idp.example.com/userinfo",
		ClientID:    "c",
	})
	if _, _, err := p.ExchangeCode("bad", ""); err == nil || !strings.Contains(err.Error(), "400") {
		t.Fatalf("expected status error, got %v", err)
	}
}

func TestGenericOAuthGetUserInfo(t *testing.T) {
	var authHeader string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"42","email":"u@example.com","name":"U","login":"uu"}`))
	}))
	defer srv.Close()

	p := NewOAuth2Provider(OAuth2ProviderConfig{
		Name:        "test",
		AuthURL:     "https://idp.example.com/authorize",
		TokenURL:    "https://idp.example.com/token",
		UserInfoURL: srv.URL,
		ClientID:    "c",
	})
	info, err := p.GetUserInfo("token-1")
	if err != nil {
		t.Fatal(err)
	}
	if authHeader != "Bearer token-1" {
		t.Fatalf("Authorization = %q", authHeader)
	}
	if oauthString(info, "email") != "u@example.com" || oauthString(info, "id") != "42" || oauthString(info, "name", "login") != "U" {
		t.Fatalf("unexpected user info: %v", info)
	}
}

func TestOAuthProviderPresets(t *testing.T) {
	g := NewGoogleOAuthProvider("gid", "gsec", "https://app/cb").(*genericOAuthProvider)
	if g.cfg.Name != "google" || !strings.HasPrefix(g.cfg.AuthURL, "https://accounts.google.com/") {
		t.Fatalf("google preset wrong: %+v", g.cfg)
	}
	gh := NewGitHubOAuthProvider("hid", "hsec", "https://app/cb").(*genericOAuthProvider)
	if gh.cfg.Name != "github" || !strings.HasPrefix(gh.cfg.TokenURL, "https://github.com/") {
		t.Fatalf("github preset wrong: %+v", gh.cfg)
	}
}
